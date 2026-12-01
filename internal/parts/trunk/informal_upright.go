package trunk

import (
	"image"
	"math"

	"github.com/HighSkai/bitsai/internal/canvas"
	"github.com/HighSkai/bitsai/internal/palette"
	"github.com/HighSkai/bitsai/internal/parts"
)

// informalUpright (Moyogi): an S-curve with a branch socket on the outside of
// each bend, and the apex roughly over the base.
func informalUpright(g *parts.Gen) {
	a, r, c := g.A, g.R, g.C
	bx, by := float64(a.Base.X)+0.5, float64(a.Base.Y)+1
	// pot length is about 2/3 of tree height
	a.TreeH = math.Min(1.5*float64(a.PotR-a.PotL+1), by-2) * g.Budget
	h := a.TreeH * 0.86
	r0 := float64(a.PotH) / 2 // trunk as thick as the pot is deep
	amp := h * (0.1 + 0.06*r.Float64())
	side := float64(1 - 2*r.IntN(2))

	ts := []float64{0, 0.1, 0.3, 0.5, 0.68, 0.85, 1}
	ctrl := make([]canvas.P, len(ts))
	sides := make([]int, len(ts))
	for i, t := range ts {
		off := 0.0
		switch {
		case i == len(ts)-1:
			off = r.Float64()*4 - 2
		case i >= 2:
			s := side
			if i%2 == 1 {
				s = -side
			}
			off = s * amp * (1 - 0.5*t) * (0.75 + 0.5*r.Float64())
			sides[i] = int(s)
		}
		ctrl[i] = canvas.P{X: bx + off, Y: by - h*t, R: 0.9 + (r0-0.9)*math.Pow(1-t, 1.2)}
	}
	path := canvas.Spline(ctrl, 0.5)
	for i := range path { // root flare
		if u := (by - path[i].Y) / h; u < 0.12 {
			path[i].R += r0 * 0.5 * (1 - u/0.12) * (1 - u/0.12)
		}
	}
	canvas.Tube(c, path, g.Mat, parts.DepthTrunk)
	for _, d := range []float64{-1, 1} { // surface roots, kept inside the soil
		ex := int(math.Round(bx + d*r0*(2+r.Float64())))
		ex = max(a.OpenL+2, min(a.OpenR-2, ex))
		canvas.Tube(c, []canvas.P{{X: bx, Y: by - 2, R: r0 * 0.5}, {X: float64(ex) + 0.5, Y: float64(a.Ground(ex)) + 0.5, R: 0.6}}, g.Mat, parts.DepthTrunk)
	}
	// bark plates: short darker dashes on the lit and base faces
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			if s := c.SlotAt(x, y); (s == palette.Base || s == palette.Light) && r.Float64() < 0.08 {
				c.Restyle(x, y, s-1)
				if c.SlotAt(x+1, y) == s {
					c.Restyle(x+1, y, s-1)
				}
			}
		}
	}
	c.Erase(func(x, y int) bool { return y > a.Ground(x) }) // the soil hides the rest
	canvas.Outline(c)

	for i := 2; i < len(ts)-1; i++ {
		p := ctrl[i]
		a.Sockets = append(a.Sockets, parts.Socket{X: p.X, Y: p.Y, Side: sides[i], Thick: p.R})
		if q := ctrl[i+1]; i+1 < len(ts)-1 {
			a.Sockets = append(a.Sockets, parts.Socket{X: (p.X + q.X) / 2, Y: (p.Y + q.Y) / 2, Thick: (p.R + q.R) / 2})
		}
	}
	top := ctrl[len(ctrl)-1]
	a.Apex = image.Pt(int(top.X), int(top.Y))
	a.Bark = g.Mat
}
