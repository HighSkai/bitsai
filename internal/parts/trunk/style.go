package trunk

import (
	"math"
	"math/rand/v2"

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
	wind    bool      // windswept: every branch grows downwind
	shari   bool      // a spiral of bare deadwood up the trunk and a dead jin above the crown
}

func (s style) generate(g *parts.Gen) {
	a, r, c := g.A, g.R, g.C
	bx, by := float64(a.Base.X)+0.5, float64(a.Base.Y)+1
	a.TreeH = treeH(g, by)
	h := a.TreeH * s.height
	r0 := s.thick * baseR(a)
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
	ctrl, sides := bend(r, bx, by, h, r0, lean*s.lean*h, amp, side, s.ts)
	stem(c, ctrl, h, r0, g.Mat)
	roots(g, bx, r0)
	top := ctrl[len(ctrl)-1]
	w := a.TreeH * 0.2
	if s.shari {
		shari(c, ctrl, h, r)
		w = a.TreeH * 0.17
		jin := []canvas.P{{X: top.X, Y: top.Y + 1, R: 1.1}}
		for _, k := range []float64{0.12, 0.24} {
			jin = append(jin, canvas.P{X: top.X + lean*k*a.TreeH*(0.2+0.5*r.Float64()), Y: top.Y - k*a.TreeH, R: 1.1 - 2*k})
		}
		canvas.Tube(c, canvas.Spline(jin, 0.5), deadwood, parts.DepthTrunk)
	}
	finish(g)

	n := len(a.Sockets)
	addSockets(a, ctrl, sides, s.ts, s.sockets, float64(a.Base.Y), 1)
	if s.wind {
		for i := n; i < len(a.Sockets); i++ {
			a.Sockets[i].Side = int(lean)
		}
	}
	a.Crowns = append(a.Crowns, parts.Crown{X: math.Floor(top.X) + 0.5, Y: math.Floor(top.Y) + 1, W: w})
	a.Bark = g.Mat
}

var deadwood = palette.ID("deadwood")

// treeH is the tree's height budget: the pot is about 2/3 of the tree's
// height (its length, or its height for tall cascade pots).
func treeH(g *parts.Gen, by float64) float64 {
	a := g.A
	return math.Min(1.5*float64(max(a.PotR-a.PotL+1, a.PotH)), by-2) * g.Budget
}

// baseR is a trunk as thick as the pot is deep, but no thicker than the
// deepest ordinary pot or half the opening, so tall cascade pots stay in proportion.
func baseR(a *parts.Anchors) float64 {
	return float64(min(a.PotH, 9, (a.OpenR-a.OpenL)/2)) / 2
}

// bend returns control points for a stem rising h px from (bx, by): its apex
// lean px to the side, bending amp px alternately from side, with the side of
// each bend.
func bend(r *rand.Rand, bx, by, h, r0, lean, amp, side float64, ts []float64) ([]canvas.P, []int) {
	ctrl := make([]canvas.P, len(ts))
	sides := make([]int, len(ts))
	for i, t := range ts {
		off := lean * math.Pow(t, 1.4)
		switch {
		case i == len(ts)-1:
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
	return ctrl, sides
}

// stem draws a tapered trunk through ctrl, flaring where it meets the soil
// (the lowest 12% of h).
func stem(c *canvas.Canvas, ctrl []canvas.P, h, r0 float64, mat uint8) []canvas.P {
	by := ctrl[0].Y
	path := canvas.Spline(ctrl, 0.5)
	for i := range path {
		u := (by - path[i].Y) / h
		if u >= 0.12 {
			break // cascades come back down later; they do not flare again
		}
		path[i].R += r0 * 0.5 * (1 - u/0.12) * (1 - u/0.12)
	}
	canvas.Tube(c, path, mat, parts.DepthTrunk)
	return path
}

// roots draws two surface roots that hug the soil, kept inside the pot.
func roots(g *parts.Gen, bx, r0 float64) {
	a, r := g.A, g.R
	for _, d := range []float64{-1, 1} {
		ex := int(math.Round(bx + d*r0*(2+r.Float64())))
		ex = max(a.OpenL+2, min(a.OpenR-2, ex))
		n := max(1, int(math.Abs(float64(ex)+0.5-bx)))
		var root []canvas.P
		for k := 0; k <= n; k++ {
			x, t := bx+d*float64(k), float64(k)/float64(n)
			root = append(root, canvas.P{X: x, Y: float64(a.Ground(int(math.Floor(x)))) + 0.5, R: r0*0.5*(1-t) + 0.6*t})
		}
		canvas.Tube(g.C, root, g.Mat, parts.DepthTrunk)
	}
}

// finish textures the bark with short darker dashes on the lit and base faces
// (dark marks on birch), hides what the soil covers and outlines the wood.
func finish(g *parts.Gen) {
	a, r, c := g.A, g.R, g.C
	birch := palette.ID("birch")
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			if t := c.SlotAt(x, y); (t == palette.Base || t == palette.Light) && r.Float64() < 0.08 {
				mark := t - 1
				if c.Mat[y*c.W+x] == birch {
					mark = palette.Deep
				}
				c.Restyle(x, y, mark)
				if c.SlotAt(x+1, y) == t {
					c.Restyle(x+1, y, mark)
				}
			}
		}
	}
	// the soil hides the rest; a cascade hanging beside the pot stays
	c.Erase(func(x, y int) bool { return x >= a.PotL && x <= a.PotR && y > a.Ground(x) })
	canvas.Outline(c)
}

// addSockets hands the branches a socket on the outside of each bend from
// height from up, and a back socket between bends. y0 is the stem's base row
// and scale its size next to the main stem.
func addSockets(a *parts.Anchors, ctrl []canvas.P, sides []int, ts []float64, from, y0, scale float64) {
	span := y0 - math.Floor(ctrl[len(ctrl)-1].Y)
	add := func(x, y float64, side int, thick float64) {
		a.Sockets = append(a.Sockets, parts.Socket{X: x, Y: y, Side: side, Thick: thick, T: (y0 - y) / span, Scale: scale})
	}
	for i := 2; i < len(ts)-1; i++ {
		p := ctrl[i]
		if ts[i] < from {
			continue
		}
		add(p.X, p.Y, sides[i], p.R)
		if q := ctrl[i+1]; i+1 < len(ts)-1 {
			add((p.X+q.X)/2, (p.Y+q.Y)/2, 0, (p.R+q.R)/2)
		}
	}
}

// shari strips a band of bark that spirals up the trunk, baring the deadwood
// beneath; the wood keeps the trunk's shading.
func shari(c *canvas.Canvas, ctrl []canvas.P, h float64, r *rand.Rand) {
	by, phase, turns := ctrl[0].Y, r.Float64()*2*math.Pi, 1.2+0.6*r.Float64()
	for _, p := range canvas.Spline(ctrl, 0.5) {
		u := (by - p.Y) / h
		if u < 0.06 || p.R < 1.6 { // thin wood stays alive, so branches keep their bark to join
			continue
		}
		cx := p.X + 0.5*p.R*math.Sin(phase+2*math.Pi*turns*u)
		hw := 0.35 * p.R
		for x := int(math.Floor(cx - hw)); x <= int(math.Floor(cx+hw)); x++ {
			if y := int(p.Y); c.Filled(x, y) {
				c.Set(x, y, deadwood, c.SlotAt(x, y), parts.DepthTrunk)
			}
		}
	}
}
