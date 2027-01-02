package camapp

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"image"
	"io"
	"path"
	"strings"
	"time"

	"github.com/sj14/darts-o-mat/internal/cam/vision"
	"github.com/sj14/darts-o-mat/internal/common/buildinfo"
)

type replaySetup struct {
	board BoardConfig
	empty []*image.RGBA
}

// ExportEvent writes a self-contained recording for analyze.
func (a *App) ExportEvent(w io.Writer, target Event, expected string) error {
	if target.setup == nil {
		return ErrNoTrace
	}
	z := zip.NewWriter(w)
	writePNG := func(name string, img *image.RGBA) error {
		f, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			return err
		}
		return EncodeFrame(f, img)
	}
	writeJSON := func(name string, value any) error {
		f, err := z.Create(name)
		if err != nil {
			return err
		}
		enc := json.NewEncoder(f)
		enc.SetIndent("", "  ")
		return enc.Encode(value)
	}
	setup := target.setup
	for i, c := range setup.board.Cameras {
		if path.Base(c.Name) != c.Name || strings.Contains(c.Name, `\`) {
			return fmt.Errorf("invalid camera name %q", c.Name)
		}
		if c.Empty != "" {
			if err := writePNG(c.Empty, setup.empty[i]); err != nil {
				return err
			}
		}
	}
	if err := writeJSON(configFile, Config{Boards: []BoardConfig{setup.board}}); err != nil {
		return err
	}
	result := "takeout"
	if target.Kind == vision.EventDart {
		result = target.Dart.String()
	}
	meta := struct {
		Version   string        `json:"version"`
		ID        int           `json:"event"`
		Time      time.Time     `json:"time"`
		Result    string        `json:"result"`
		Expected  string        `json:"expected,omitempty"`
		Detection *vision.Event `json:"detection"`
	}{buildinfo.Version(), target.ID, target.Time, result, expected, target.Event}
	if err := writeJSON("event.json", meta); err != nil {
		return err
	}
	for _, e := range a.turn(target) {
		for i := range e.Cameras {
			for _, kind := range []string{"before", "after"} {
				name := "images/" + e.FrameName(i, kind)
				img, err := e.frame(i, kind)
				if err != nil {
					return err
				}
				if err := writePNG(name, img); err != nil {
					return err
				}
			}
		}
	}
	return z.Close()
}
