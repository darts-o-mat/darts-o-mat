package camapp

import (
	"fmt"
	"image"
	"image/png"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/sj14/darts-o-mat/internal/cam/vision"
)

// maxEvents is how many detections of a board are shown: a turn (takeout and three
// darts) and one more. Original frames cost up to 22 MB per detection at 3×1280×720.
const maxEvents = 5

// Event is a detection, as kept to show it.
type Event struct {
	ID int
	// BoardID is the board it was detected at.
	BoardID int
	Time    time.Time
	// Event is the detection without its frames (Before and After are nil).
	*vision.Event
	// Cameras are the names of the cameras by their index in the vision.Event.
	Cameras []string
	// Game is the game the server entered the dart in, 0 if it wasn't reported;
	// ReportErr is why the server didn't take it. While Sending, the server hasn't
	// answered yet; ReportErr is then why the last try failed (see reporter).
	Game      int64
	ReportErr error
	Sending   bool

	frames map[frameKey]*image.RGBA // read-only, shared with the watcher
	setup  *replaySetup             // shared by all events of one detection run
}

// frameKey names a camera's frame of a detection: kind is "before" or "after".
type frameKey struct {
	camera int
	kind   string
}

// reportResult is what became of reporting an event, see setReport.
type reportResult struct {
	game    int64
	err     error
	sending bool
}

// newEventID returns the ID for a new detection, before AddEvent keeps it: its report is
// sent at once and may be answered before.
func (a *App) newEventID() int {
	a.evMu.Lock()
	defer a.evMu.Unlock()
	a.nextID++
	return a.nextID
}

// setReport records what became of reporting a detection (reporter.result) and tells the
// pages showing it.
func (a *App) setReport(r report, game int64, err error, sending bool) {
	res := reportResult{game: game, err: err, sending: sending}
	a.evMu.Lock()
	if i := slices.IndexFunc(a.events, func(e Event) bool { return e.ID == r.event }); i >= 0 {
		a.events[i].apply(res)
	} else {
		a.reports[r.event] = res // AddEvent is still saving its frames
	}
	a.evMu.Unlock()
	a.newEvent.Notify()
}

func (e *Event) apply(r reportResult) {
	e.Game, e.ReportErr, e.Sending = r.game, r.err, r.sending
}

// Events returns the latest detections at a board, newest first.
func (a *App) Events(board int) []Event {
	a.evMu.Lock()
	defer a.evMu.Unlock()
	events := a.boardEvents(board)
	slices.Reverse(events)
	return events
}

// boardEvents returns the detections at a board, oldest first. a.evMu must be held.
func (a *App) boardEvents(board int) []Event {
	return slices.DeleteFunc(slices.Clone(a.events), func(e Event) bool { return e.BoardID != board })
}

// Event returns the detection with the given ID.
func (a *App) Event(id int) (Event, bool) {
	a.evMu.Lock()
	defer a.evMu.Unlock()
	for _, e := range a.events {
		if e.ID == id {
			return e, true
		}
	}
	return Event{}, false
}

// AddEvent retains the original frames for lossless replay. Callers must leave
// their pixels unchanged. Options.SaveDir also saves each detection as PNG.
func (a *App) AddEvent(e Event) int {
	if e.ID == 0 {
		e.ID = a.newEventID()
	}
	if e.Time.IsZero() {
		e.Time = time.Now()
	}

	before, after := e.Before, e.After
	e.frames = make(map[frameKey]*image.RGBA)
	_ = eachFrame(before, after, func(k frameKey, img *image.RGBA) error {
		e.frames[k] = img
		return nil
	})
	withoutFrames := *e.Event
	withoutFrames.Before, withoutFrames.After = nil, nil
	e.Event = &withoutFrames

	a.evMu.Lock()
	if r, ok := a.reports[e.ID]; ok {
		e.apply(r)
		delete(a.reports, e.ID)
	}
	// Detections may arrive out of order from background goroutines.
	i, _ := slices.BinarySearchFunc(a.events, e.ID, func(x Event, id int) int { return x.ID - id })
	a.events = slices.Insert(a.events, i, e)
	if own := a.boardEvents(e.BoardID); len(own) > maxEvents {
		old := own[:len(own)-maxEvents]
		a.events = slices.DeleteFunc(a.events, func(x Event) bool {
			return slices.ContainsFunc(old, func(o Event) bool { return o.ID == x.ID })
		})
	}
	a.evMu.Unlock()
	a.newEvent.Notify()

	if a.opts.SaveDir != "" {
		if err := a.saveFrames(e, before, after); err != nil {
			log.Printf("save the frames of event %d: %v", e.ID, err)
		}
	}
	return e.ID
}

// WatchEvents returns a channel that receives a value after new detections, e.g. to
// update a page showing them, and a function to stop watching.
func (a *App) WatchEvents() (<-chan struct{}, func()) {
	return a.newEvent.Subscribe()
}

// eachFrame calls f with every frame of a detection, before and after per camera, until
// f returns an error.
func eachFrame(before, after []*image.RGBA, f func(frameKey, *image.RGBA) error) error {
	for kind, imgs := range map[string][]*image.RGBA{"before": before, "after": after} {
		for i, img := range imgs {
			if img == nil {
				continue
			}
			if err := f(frameKey{i, kind}, img); err != nil {
				return err
			}
		}
	}
	return nil
}

// FrameName returns the file name of a camera's frame of a detection, like
// 003-cam1-before.png, as darts-o-cam analyze reads them.
func (e Event) FrameName(camera int, kind string) string {
	return fmt.Sprintf("%03d-%s-%s.png", e.ID, e.Cameras[camera], kind)
}

// EncodeFrame writes a lossless camera frame for replay.
func EncodeFrame(w io.Writer, img image.Image) error {
	enc := png.Encoder{CompressionLevel: png.BestSpeed} // hardly larger than the default, 25 % faster
	return enc.Encode(w, img)
}

// saveFrames writes a detection's frames into Options.SaveDir as PNG: lossless, so
// darts-o-cam analyze computes exactly what the detection did. A JPEG changed the result
// in borderline cases (2026-10-22, event 211: cam1 found a dart live, not in the JPEGs),
// but a PNG takes about 3 times as long to encode (~0.6 s per detection with three
// cameras), too much for every detection, so only with -save.
func (a *App) saveFrames(e Event, before, after []*image.RGBA) error {
	return eachFrame(before, after, func(k frameKey, img *image.RGBA) error {
		return WritePNG(filepath.Join(a.opts.SaveDir, e.FrameName(k.camera, k.kind)), img)
	})
}

// EventFrame returns a camera's frame before or after a detection (kind "before" or
// "after") for read-only use, and the detection; false if there is no such detection, camera or
// frame.
func (a *App) EventFrame(id, camera int, kind string) (*image.RGBA, Event, bool) {
	e, ok := a.Event(id)
	if !ok || camera < 0 || camera >= len(e.Cameras) {
		return nil, Event{}, false
	}
	data, ok := e.frames[frameKey{camera, kind}]
	return data, e, ok
}

// WritePNG saves a camera frame or an annotated image losslessly.
func WritePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := EncodeFrame(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// frame returns a camera's original frame (kind "before" or "after").
func (e Event) frame(camera int, kind string) (*image.RGBA, error) {
	data, ok := e.frames[frameKey{camera, kind}]
	if !ok {
		return nil, fmt.Errorf("no frame %s of %s", kind, e.Cameras[camera])
	}
	return data, nil
}
