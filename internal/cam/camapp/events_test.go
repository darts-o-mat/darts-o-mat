package camapp

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/sj14/darts-o-mat/internal/cam/vision"
)

func TestExportEvent(t *testing.T) {
	t.Parallel()
	a, err := New(t.TempDir(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	setup := &replaySetup{board: newBoard(1, "Board"), empty: event().Before}
	setup.board.Cameras = []vision.CameraCalibration{{Name: "cam1", Empty: "cam1-empty.png"}, {Name: "cam2"}}
	add := func(board int, kind vision.EventKind) int {
		e := event()
		e.After[1].SetRGBA(2, 1, color.RGBA{31, 129, 255, 255})
		e.BoardID, e.Kind, e.setup = board, kind, setup
		return a.AddEvent(e)
	}
	add(1, vision.EventTakeout)
	add(1, vision.EventDart)
	add(2, vision.EventDart)
	id := add(1, vision.EventDart)
	add(1, vision.EventDart)
	target, _ := a.Event(id)
	var buf bytes.Buffer
	if err := a.ExportEvent(&buf, target, "T20"); err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if len(z.File) != 11 {
		t.Fatalf("got %d entries, want 8 frames, empty image and two JSON files", len(z.File))
	}
	for _, name := range []string{"images/002-cam1-before.png", "cam1-empty.png", configFile} {
		if _, err := fs.ReadFile(z, name); err != nil {
			t.Error(err)
		}
	}
	frame, err := fs.ReadFile(z, "images/004-cam2-after.png")
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(frame))
	if err != nil {
		t.Fatal(err)
	}
	if got := vision.ToRGBA(img).RGBAAt(2, 1); got != (color.RGBA{31, 129, 255, 255}) {
		t.Errorf("export changed the original pixel: %v", got)
	}
	data, err := fs.ReadFile(z, "event.json")
	if err != nil {
		t.Fatal(err)
	}
	var meta struct {
		Expected string
		Event    int
	}
	if err := json.Unmarshal(data, &meta); err != nil || meta.Expected != "T20" || meta.Event != id {
		t.Errorf("metadata: %s (%v)", data, err)
	}
}

// event returns a detection of two cameras with tiny frames.
func event() Event {
	frames := []*image.RGBA{image.NewRGBA(image.Rect(0, 0, 4, 4)), image.NewRGBA(image.Rect(0, 0, 4, 4))}
	return Event{Cameras: []string{"cam1", "cam2"}, Event: &vision.Event{Kind: vision.EventTakeout, Before: frames, After: frames}}
}

func files(t *testing.T, dir string) []string {
	t.Helper()
	names, err := filepath.Glob(filepath.Join(dir, "*"))
	if err != nil {
		t.Fatal(err)
	}
	return names
}

// The original frames stay in memory without writes to disk.
func TestEventFramesInMemory(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	a, err := New(dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	before := files(t, dir)

	for range maxEvents + 1 {
		a.AddEvent(event())
	}
	last := event()
	a.AddEvent(last)
	if got := files(t, dir); len(got) != len(before) {
		t.Errorf("files %v after the detections, want %v", got, before)
	}
	if _, _, ok := a.EventFrame(2, 0, "before"); ok {
		t.Error("frames of a detection no longer shown are still there")
	}
	data, e, ok := a.EventFrame(maxEvents+2, 1, "after")
	if !ok || e.FrameName(1, "after") != fmt.Sprintf("%03d-cam2-after.png", maxEvents+2) {
		t.Fatalf("newest detection's frame: %v, %q", ok, e.FrameName(1, "after"))
	}
	if data != last.After[1] {
		t.Error("expected the original camera frame")
	}
	for _, e := range a.Events(0) {
		if e.Before != nil || e.After != nil {
			t.Fatalf("detection %d includes frames in its metadata", e.ID)
		}
	}
	for _, bad := range []struct {
		camera int
		kind   string
	}{{2, "after"}, {-1, "after"}, {0, "during"}} {
		if _, _, ok := a.EventFrame(maxEvents+2, bad.camera, bad.kind); ok {
			t.Errorf("frame of camera %d, %q: want none", bad.camera, bad.kind)
		}
	}
}

// With -save, the frames of all detections are written as PNG, lossless, so darts-o-cam
// analyze computes what the detection did; those of earlier starts stay.
func TestEventFramesSaved(t *testing.T) {
	t.Parallel()
	saveDir := t.TempDir()
	old := filepath.Join(saveDir, "099-cam1-before.png")
	if err := os.WriteFile(old, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := New(t.TempDir(), Options{SaveDir: saveDir})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	first := event()
	noisy := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for i := range noisy.Pix {
		noisy.Pix[i] = byte(i * 37)
		if i%4 == 3 {
			noisy.Pix[i] = 255 // opaque, like a camera's frame
		}
	}
	first.After = []*image.RGBA{noisy, noisy}
	a.AddEvent(first)
	for range maxEvents + 1 {
		a.AddEvent(event())
	}
	if got := len(files(t, saveDir)); got != (maxEvents+2)*2*2+1 {
		t.Errorf("%d frames on disk, want all %d plus the old one", got, (maxEvents+2)*2*2)
	}
	f, err := os.Open(filepath.Join(saveDir, "001-cam2-after.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	saved, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(vision.ToRGBA(saved).Pix, noisy.Pix) {
		t.Error("the saved frame differs from the detection's")
	}
}

// The report of a detection is sent at once and may be answered before the detection is
// kept: the answer is shown all the same, and later
// ones replace it.
func TestReportBeforeEventIsKept(t *testing.T) {
	t.Parallel()
	a, err := New(t.TempDir(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	e := event()
	e.ID, e.Sending = a.newEventID(), true
	a.setReport(report{event: e.ID}, 7, nil, false)
	a.AddEvent(e)
	if got, _ := a.Event(e.ID); got.Sending || got.Game != 7 {
		t.Errorf("event %+v, want it entered in game 7", got)
	}
	a.setReport(report{event: e.ID}, 0, errStopped, false)
	if got, _ := a.Event(e.ID); got.Game != 0 || got.ReportErr != errStopped {
		t.Errorf("after another answer: game %d, %v", got.Game, got.ReportErr)
	}
}
