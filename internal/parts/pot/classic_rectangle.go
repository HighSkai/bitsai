package pot

import (
	"math"

	"github.com/HighSkai/bitsai/art"
	"github.com/HighSkai/bitsai/internal/palette"
	"github.com/HighSkai/bitsai/internal/parts"
)

var classicRectangleArt = art.Template("pot_classic_rectangle")

func classicRectangle(g *parts.Gen) {
	a, r, c := g.A, g.R, g.C
	s := float64(c.W) / 64 // the art was tuned on the 64 px canvas
	length := int(math.Round(s * float64(30+2*r.IntN(4))))
	t := classicRectangleArt.Fit(int(math.Round(s * float64(len(classicRectangleArt.Left)))))
	h := len(t.Left)
	x0, y0 := (c.W-length)/2, c.H-1-h // the last row is the cast shadow
	t.Stamp(c, x0, y0, length, g.Mat, parts.DepthPot)

	// glaze speckle on the front face
	density := r.Float64() * 0.05
	for y := y0 + 3; y < y0+h-2; y++ {
		for x := x0; x < x0+length; x++ {
			if c.SlotAt(x, y) == palette.Base && r.Float64() < density {
				c.Restyle(x, y, palette.Shade+2*uint8(r.IntN(2)))
			}
		}
	}
	shadow := palette.ID("shadow")
	for x := x0 + 1; x < x0+length-1; x++ {
		c.Set(x, y0+h, shadow, palette.Base, parts.DepthShadow)
	}

	a.RimY, a.PotL, a.PotR, a.PotH = y0, x0, x0+length-1, h
	a.OpenL, a.OpenR = x0+2, x0+length-3
	// rectangles plant off-center, at about the 1/3 point
	third := (a.OpenR - a.OpenL) / 3
	a.PlantX = a.OpenL + third
	if r.IntN(2) == 0 {
		a.PlantX = a.OpenR - third
	}
}
