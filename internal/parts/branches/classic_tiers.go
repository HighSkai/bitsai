package branches

import (
	"math"

	"github.com/HighSkai/bitsai/internal/canvas"
	"github.com/HighSkai/bitsai/internal/parts"
)

// classicTiers: alternating left, right and back, shorter going up. Each
// branch dips slightly, then its tip rises, the way wired bonsai branches do.
func classicTiers(g *parts.Gen) {
	a, r, c := g.A, g.R, g.C
	span := float64(a.Base.Y - a.Apex.Y)
	for _, s := range a.Sockets {
		t := (float64(a.Base.Y) - s.Y) / span
		if t > 0.8 {
			continue // the top of the tree is the apex pad's job
		}
		side, depth, padDepth, back := float64(s.Side), parts.DepthBranch, parts.DepthPad, false
		length := a.TreeH * (0.5 - 0.3*t) * (0.85 + 0.3*r.Float64())
		lift := 0.1
		if s.Side == 0 {
			side, depth, padDepth, back = float64(1-2*r.IntN(2)), parts.DepthBackBranch, parts.DepthBackPad, true
			length *= 0.55
			lift = 0.35
		}
		rad := math.Max(0.6, s.Thick*0.5)
		droop := length * 0.06
		pts := []canvas.P{
			{X: s.X, Y: s.Y, R: rad},
			{X: s.X + side*length*0.35, Y: s.Y + droop - length*lift*0.3, R: rad * 0.75},
			{X: s.X + side*length*0.7, Y: s.Y + droop*0.3 - length*lift*0.6, R: rad * 0.55},
			{X: s.X + side*length, Y: s.Y - length*lift, R: 0.55},
		}
		canvas.Tube(c, canvas.Spline(pts, 0.5), a.Bark, depth)
		w := length * 0.45
		h := math.Max(2.6, w*0.5)
		a.Tips = append(a.Tips, parts.Tip{X: s.X + side*length*0.68, Y: s.Y - length*lift*0.7 - h*0.3, W: w, H: h, Depth: padDepth, Back: back})
	}
	w := a.TreeH * 0.2
	a.Tips = append(a.Tips, parts.Tip{X: float64(a.Apex.X) + 0.5, Y: float64(a.Apex.Y) + 1, W: w, H: w * 0.62, Depth: parts.DepthPad})
	canvas.Thin(c)
	canvas.Outline(c)
}
