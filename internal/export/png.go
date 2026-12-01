// Package export writes a canvas to files.
package export

import (
	"image"
	"image/color"
	"image/png"
	"io"

	"github.com/HighSkai/bitsai/internal/canvas"
)

// PNG writes c scaled up with hard pixel edges; empty pixels stay transparent.
func PNG(w io.Writer, c *canvas.Canvas, scale int) error {
	img := image.NewNRGBA(image.Rect(0, 0, c.W*scale, c.H*scale))
	for y := range c.H * scale {
		for x := range c.W * scale {
			img.SetNRGBA(x, y, color.NRGBA(c.Px[(y/scale)*c.W+x/scale]))
		}
	}
	return png.Encode(w, img)
}
