package soil

import (
	"image"
	"math"

	"github.com/HighSkai/bitsai/internal/palette"
	"github.com/HighSkai/bitsai/internal/parts"
)

func akadama(g *parts.Gen) {
	a, r, c := g.A, g.R, g.C
	l, rt := a.OpenL+1, a.OpenR-1
	a.Surface = make([]int, c.W)
	for i := range a.Surface {
		a.Surface[i] = -1
	}
	mound := 1 + r.Float64()*1.5 // rise toward the trunk, in px
	reach := float64(rt-l) * (0.45 + 0.2*r.Float64())
	for x := l; x <= rt; x++ {
		d := float64(x-a.PlantX) / reach
		top := a.RimY - 2 - int(math.Round(mound*math.Max(0, 1-d*d)))
		if x == l || x == rt {
			top++ // the heap rounds off at the rim
		}
		a.Surface[x] = top
		for y := top; y < a.RimY; y++ {
			slot := palette.Base
			if y == top {
				slot = palette.Shade // back edge, in the rim's shadow
			}
			c.Set(x, y, g.Mat, slot, parts.DepthSoil)
		}
	}
	// granules on a jittered grid, so they never clump
	for y := a.RimY - 1; y > a.RimY-5; y -= 2 {
		for x := l + r.IntN(3); x < rt; x += 3 {
			if gx := x + r.IntN(2); y > a.Surface[gx] {
				c.Set(gx, y, g.Mat, palette.Light, parts.DepthSoil)
			}
		}
	}
	a.Base = image.Pt(a.PlantX, a.Surface[a.PlantX])
}
