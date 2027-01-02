package camui

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"time"

	"github.com/sj14/darts-o-mat/internal/cam/camapp"
	"github.com/sj14/darts-o-mat/internal/cam/vision"
)

func (ui *UI) preview(w http.ResponseWriter, r *http.Request) {
	c, ok := ui.camera(w, r)
	if !ok {
		return
	}
	img, ok := latest(w, c)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "multipart/x-mixed-replace; boundary=frame")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprint(w, "--frame\r\n")
	controller := http.NewResponseController(w)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	var buf bytes.Buffer
	for {
		buf.Reset()
		if err := jpeg.Encode(&buf, previewImage(img, c), nil); err != nil {
			return
		}
		fmt.Fprintf(w, "Content-Type: image/jpeg\r\nContent-Length: %d\r\n\r\n", buf.Len())
		if _, err := w.Write(buf.Bytes()); err != nil {
			return
		}
		fmt.Fprint(w, "\r\n--frame\r\n")
		if controller.Flush() != nil {
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-tick.C:
		}
		// A reconnect can replace the live camera during the stream.
		c, ok = ui.app.Camera(c.Name)
		if !ok || c.Live == nil {
			return
		}
		img, _ = c.Live.Latest()
		if img == nil {
			return
		}
	}
}

func previewImage(img *image.RGBA, c camapp.CameraState) *image.RGBA {
	const width = 640
	b := img.Bounds()
	if b.Dx() > width {
		height := max(1, b.Dy()*width/b.Dx())
		small := image.NewRGBA(image.Rect(0, 0, width, height))
		for y := range height {
			for x := range width {
				small.SetRGBA(x, y, img.RGBAAt(b.Min.X+x*b.Dx()/width, b.Min.Y+y*b.Dy()/height))
			}
		}
		img = small
	}
	if !c.Calibrated {
		return img
	}
	m, err := c.Mapping()
	if err != nil {
		return img
	}
	// Map preview pixels back to camera pixels before applying the calibration.
	for i := 0; i < 9; i += 3 {
		m.ToBoard[i] *= float64(b.Dx()) / float64(img.Bounds().Dx())
		m.ToBoard[i+1] *= float64(b.Dy()) / float64(img.Bounds().Dy())
	}
	drawn, err := vision.DrawBoard(img, m, color.RGBA{0, 255, 255, 255})
	if err != nil {
		return img
	}
	return drawn
}
