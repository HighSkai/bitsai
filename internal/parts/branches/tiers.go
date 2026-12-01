package branches

import (
	"math"

	"github.com/HighSkai/bitsai/internal/canvas"
	"github.com/HighSkai/bitsai/internal/parts"
)

// tiers grows one branch per trunk socket. Along a branch of length L the
// height follows L·(dip − arch)·sin(πu) − L·lift·u², so classic branches dip
// then rise, upswept ones climb, and weeping ones arch up then droop.
type tiers struct {
	reach      float64 // branch length scale
	lift       float64 // tip rise as a share of length; negative droops
	arch       float64 // mid-branch rise
	padW, padH float64 // pad half-width as a share of length, height as a share of width
	padAt      float64 // where along the branch the pad sits
	from, upTo float64 // socket height range (share of trunk height) that gets branches
	most       int     // at most this many branches; 0 means no limit
}

func (s tiers) generate(g *parts.Gen) {
	a, r, c := g.A, g.R, g.C
	span := float64(a.Base.Y - a.Apex.Y)
	floor := float64(min(a.RimY-3, a.Base.Y-3)) // weeping tips stay clear of the soil
	n := 0
	for _, sk := range a.Sockets {
		t := (float64(a.Base.Y) - sk.Y) / span
		if t < s.from || t > s.upTo || (s.most > 0 && n == s.most) {
			continue
		}
		n++
		side, depth, padDepth, back := float64(sk.Side), parts.DepthBranch, parts.DepthPad, false
		length := s.reach * a.TreeH * (0.5 - 0.3*t) * (0.85 + 0.3*r.Float64())
		lift := s.lift
		if sk.Side == 0 {
			side, depth, padDepth, back = float64(1-2*r.IntN(2)), parts.DepthBackBranch, parts.DepthBackPad, true
			length *= 0.55
			lift += 0.25
		}
		w := length * s.padW
		h := math.Max(2.6, w*s.padH)
		at := func(u float64) (float64, float64) {
			y := sk.Y + length*((0.06-s.arch)*math.Sin(math.Pi*u)-lift*u*u)
			return sk.X + side*length*u, math.Min(y, floor-h)
		}
		rad := math.Max(0.6, sk.Thick*0.5)
		var pts []canvas.P
		for i, u := range []float64{0, 0.35, 0.7, 1} {
			x, y := at(u)
			pts = append(pts, canvas.P{X: x, Y: y, R: math.Max(0.55, rad*(1-0.3*float64(i)))})
		}
		canvas.Tube(c, canvas.Spline(pts, 0.5), a.Bark, depth)
		sx, sy := at(s.padAt)
		a.Tips = append(a.Tips, parts.Tip{X: sx, Y: sy - h*0.3, W: w, H: h, SX: sx, SY: sy, Depth: padDepth, Back: back})
	}
	w := a.TreeH * 0.2
	ax, ay := float64(a.Apex.X)+0.5, float64(a.Apex.Y)+1
	a.Tips = append(a.Tips, parts.Tip{X: ax, Y: ay, W: w, H: w * 0.62, SX: ax, SY: ay, Depth: parts.DepthPad})
	canvas.Thin(c)
	canvas.Outline(c)
}
