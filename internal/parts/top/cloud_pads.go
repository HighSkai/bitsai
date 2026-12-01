package top

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/HighSkai/bitsai/internal/canvas"
	"github.com/HighSkai/bitsai/internal/palette"
	"github.com/HighSkai/bitsai/internal/parts"
)

func cloudPads(g *parts.Gen) {
	tips := slices.Clone(g.A.Tips)
	// back pads first, then bottom-up, so higher pads overlap lower ones
	slices.SortStableFunc(tips, func(p, q parts.Tip) int {
		if p.Back != q.Back {
			if p.Back {
				return -1
			}
			return 1
		}
		return cmp.Compare(q.Y, p.Y)
	})
	for _, t := range tips {
		pad := canvas.New(g.C.W, g.C.H)
		drawPad(pad, t, g.Mat, g.R)
		canvas.Composite(g.C, pad)
	}
}

// drawPad builds a pad from leaf clumps: a full-width lower row with a narrower
// row on top. Each clump is lit from the top-left, and the whole pad darkens
// toward its underside.
func drawPad(c *canvas.Canvas, t parts.Tip, mat uint8, r *rand.Rand) {
	type clump struct{ x, y, r float64 }
	var cl []clump
	rc := math.Max(2, t.H*0.75)
	// row spaces clumps at most 1.3 radii apart, so neighbors always overlap
	row := func(cy, halfW, rad float64) {
		n := 1 + int(math.Ceil(2*halfW/(rad*1.3)))
		for i := range n {
			u := 0.0
			if n > 1 {
				u = float64(i)/float64(n-1)*2 - 1
			}
			cl = append(cl, clump{t.X + u*halfW + r.Float64() - 0.5, cy + r.Float64()*0.8 - 0.4, rad * (0.9 + 0.2*r.Float64())})
		}
	}
	halfW := math.Max(0, t.W-rc)
	row(t.Y+t.H*0.3, halfW, rc)
	row(t.Y-t.H*0.25, halfW*0.65, rc*0.95)
	row(t.Y-t.H*0.7, halfW*0.25, rc*0.8) // crown

	top, bottom := math.Inf(1), t.Y+t.H*0.75 // flat underside
	for _, k := range cl {
		top = math.Min(top, k.y-k.r)
	}
	for _, k := range cl {
		for y := int(math.Floor(k.y - k.r)); y <= int(math.Ceil(k.y+k.r)); y++ {
			for x := int(math.Floor(k.x - k.r)); x <= int(math.Ceil(k.x+k.r)); x++ {
				dx, dy := float64(x)+0.5-k.x, float64(y)+0.5-k.y
				if dx*dx+dy*dy > k.r*k.r || float64(y)+0.5 > bottom {
					continue
				}
				l := -(dx + dy) / (k.r * math.Sqrt2)
				v := (float64(y) + 0.5 - top) / (bottom - top)
				slot := canvas.Shade(0.6*l + 1.1*(0.4-v))
				if t.Back {
					slot = max(palette.Deep, slot-1)
				}
				c.Set(x, y, mat, slot, t.Depth)
			}
		}
	}
	canvas.Outline(c)
}
