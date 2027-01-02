package camui

import (
	"image"
	"image/color"
	"testing"

	"github.com/sj14/darts-o-mat/internal/cam/camapp"
	"github.com/sj14/darts-o-mat/internal/cam/vision"
)

func TestPreviewImage(t *testing.T) {
	t.Parallel()
	frame := image.NewRGBA(image.Rect(0, 0, 1280, 720))
	c := camapp.CameraState{Calibrated: true}
	c.Refined = &vision.Homography{1, 0, -640, 0, 1, -360, 0, 0, 1}
	preview := previewImage(frame, c)
	if preview.Bounds().Size() != image.Pt(640, 360) {
		t.Fatal(preview.Bounds())
	}
	// The outer double ring is 170 camera pixels from the bull.
	if preview.RGBAAt(405, 180) != (color.RGBA{0, 255, 255, 255}) {
		t.Error("grid missing at scaled double ring")
	}
	if frame.RGBAAt(810, 360).A != 0 {
		t.Error("grid drawn on detection frame")
	}
	small := image.NewRGBA(image.Rect(0, 0, 320, 240))
	if previewImage(small, camapp.CameraState{}) != small {
		t.Error("small uncalibrated frame should pass through unchanged")
	}
}
