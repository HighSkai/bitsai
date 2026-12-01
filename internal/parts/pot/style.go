package pot

import (
	"math"

	"github.com/HighSkai/bitsai/internal/canvas"
	"github.com/HighSkai/bitsai/internal/palette"
	"github.com/HighSkai/bitsai/internal/parts"
)

// style is a pot shape: a hand-drawn template stretched to a seeded length.
type style struct {
	art      canvas.Template
	min, max int    // length range on the 64 px canvas (even steps)
	rows     int    // height on the 64 px canvas; 0 means the template's own
	center   bool   // plant at the center instead of the 1/3 point
	accent   string // material for template slots 7–9 (gold, cobalt paint)
}

func (p style) generate(g *parts.Gen) {
	a, r, c := g.A, g.R, g.C
	s := float64(c.W) / 64 // the art was tuned on the 64 px canvas
	length := int(math.Round(s * float64(p.min+2*r.IntN((p.max-p.min)/2+1))))
	rows := p.rows
	if rows == 0 {
		rows = len(p.art.Left)
	}
	t := p.art.Fit(int(math.Round(s * float64(rows))))
	h := len(t.Left)
	x0, y0 := (c.W-length)/2, c.H-1-h // the last row is the cast shadow
	accent := g.Mat
	if p.accent != "" {
		accent = palette.ID(p.accent)
	}
	t.Stamp(c, x0, y0, length, g.Mat, accent, parts.DepthPot)

	// glaze speckle on the front face, never on gold or paint
	density := r.Float64() * 0.05
	for y := y0 + 3; y < y0+h-2; y++ {
		for x := x0; x < x0+length; x++ {
			if c.SlotAt(x, y) == palette.Base && c.Mat[y*c.W+x] == g.Mat && r.Float64() < density {
				c.Restyle(x, y, palette.Shade+2*uint8(r.IntN(2)))
			}
		}
	}
	// cast shadow, one pixel wider than the foot on each side
	shadow := palette.ID("shadow")
	l, rt := x0+length, x0
	for x := x0; x < x0+length; x++ {
		if c.Filled(x, y0+h-1) {
			l, rt = min(l, x), max(rt, x)
		}
	}
	for x := l - 1; x <= rt+1; x++ {
		c.Set(x, y0+h, shadow, palette.Base, parts.DepthShadow)
	}

	a.RimY, a.PotL, a.PotR, a.PotH = y0, x0, x0+length-1, h
	a.OpenL, a.OpenR = x0+2, x0+length-3
	a.PlantX = (a.OpenL + a.OpenR) / 2
	if !p.center { // rectangles and ovals plant off-center, at about the 1/3 point
		third := (a.OpenR - a.OpenL) / 3
		a.PlantX = a.OpenL + third
		if r.IntN(2) == 0 {
			a.PlantX = a.OpenR - third
		}
	}
}
