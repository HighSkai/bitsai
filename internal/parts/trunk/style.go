package trunk

import (
	"image"
	"math"

	"github.com/HighSkai/bitsai/internal/canvas"
	"github.com/HighSkai/bitsai/internal/palette"
	"github.com/HighSkai/bitsai/internal/parts"
)

// style is a trunk shape: a tapered curve through control points that bend
// alternately left and right, with a branch socket on the outside of each
// bend and a back socket between bends.
type style struct {
	height  float64   // share of the tree's height the trunk takes
	thick   float64   // base radius as a share of half the pot's depth
	amp     float64   // bend size as a share of height (each seed adds up to 60%)
	lean    float64   // how far the apex leans, as a share of height
	ts      []float64 // control point heights, 0 at the base and 1 at the apex
	sockets float64   // no sockets below this height (literati stay bare)
}

func (s style) generate(g *parts.Gen) {
	a, r, c := g.A, g.R, g.C
	bx, by := float64(a.Base.X)+0.5, float64(a.Base.Y)+1
	// the pot is about 2/3 of the tree's height (its length, or its height for tall cascade pots)
	a.TreeH = math.Min(1.5*float64(max(a.PotR-a.PotL+1, a.PotH)), by-2) * g.Budget
	h := a.TreeH * s.height
	// trunk as thick as the pot is deep, but no thicker than the deepest
	// ordinary pot or half the opening, so tall cascade pots stay in proportion
	r0 := s.thick * float64(min(a.PotH, 9, (a.OpenR-a.OpenL)/2)) / 2
	amp := h * s.amp * (1 + 0.6*r.Float64())
	side := float64(1 - 2*r.IntN(2))
	// slanting trees lean toward the open side of the pot, and their first
	// branch grows opposite the lean
	lean := 1.0
	if float64(a.PlantX) > float64(a.PotL+a.PotR)/2 {
		lean = -1
	}
	if s.lean > 0 {
		side = -lean
	}

	ctrl := make([]canvas.P, len(s.ts))
	sides := make([]int, len(s.ts))
	for i, t := range s.ts {
		off := lean * s.lean * h * math.Pow(t, 1.4)
		switch {
		case i == len(s.ts)-1:
			off += r.Float64()*4 - 2
		case i >= 2:
			d := side
			if i%2 == 1 {
				d = -side
			}
			off += d * amp * (1 - 0.5*t) * (0.75 + 0.5*r.Float64())
			sides[i] = int(d)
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
	for _, d := range []float64{-1, 1} { // surface roots that hug the soil, kept inside the pot
		ex := int(math.Round(bx + d*r0*(2+r.Float64())))
		ex = max(a.OpenL+2, min(a.OpenR-2, ex))
		n := max(1, int(math.Abs(float64(ex)+0.5-bx)))
		var root []canvas.P
		for k := 0; k <= n; k++ {
			x, t := bx+d*float64(k), float64(k)/float64(n)
			root = append(root, canvas.P{X: x, Y: float64(a.Ground(int(math.Floor(x)))) + 0.5, R: r0*0.5*(1-t) + 0.6*t})
		}
		canvas.Tube(c, root, g.Mat, parts.DepthTrunk)
	}
	// bark texture: short darker dashes on the lit and base faces; birch gets dark marks
	birch := g.Mat == palette.ID("birch")
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			if t := c.SlotAt(x, y); (t == palette.Base || t == palette.Light) && r.Float64() < 0.08 {
				mark := t - 1
				if birch {
					mark = palette.Deep
				}
				c.Restyle(x, y, mark)
				if c.SlotAt(x+1, y) == t {
					c.Restyle(x+1, y, mark)
				}
			}
		}
	}
	c.Erase(func(x, y int) bool { return y > a.Ground(x) }) // the soil hides the rest
	canvas.Outline(c)

	for i := 2; i < len(s.ts)-1; i++ {
		p := ctrl[i]
		if s.ts[i] < s.sockets {
			continue
		}
		a.Sockets = append(a.Sockets, parts.Socket{X: p.X, Y: p.Y, Side: sides[i], Thick: p.R})
		if q := ctrl[i+1]; i+1 < len(s.ts)-1 {
			a.Sockets = append(a.Sockets, parts.Socket{X: (p.X + q.X) / 2, Y: (p.Y + q.Y) / 2, Thick: (p.R + q.R) / 2})
		}
	}
	top := ctrl[len(ctrl)-1]
	a.Apex = image.Pt(int(top.X), int(top.Y))
	a.Bark = g.Mat
}
