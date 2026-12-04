package soil

import (
	"image"
	"math"

	"github.com/HighSkai/bitsai/internal/palette"
	"github.com/HighSkai/bitsai/internal/parts"
)

// style is a top dressing: a band of soil in the pot's opening that mounds
// up toward the trunk, with granules scattered on it.
type style struct {
	mound float64 // smallest rise toward the trunk, in px; each seed adds up to 1.5
	top   uint8   // slot of the surface row: shaded for grit, lit for moss and snow
	grain string  // granule material, or several joined with +; empty means the soil's own
	slot  uint8   // granule slot
	raked bool    // raked ridges and lines instead of granules
}

func (s style) generate(g *parts.Gen) {
	a, r, c := g.A, g.R, g.C
	grains := []uint8{g.Mat}
	if s.grain != "" {
		_, grains = parts.Variant(s.grain)
	}
	l, rt := a.OpenL+1, a.OpenR-1
	a.Surface = make([]int, c.W)
	for i := range a.Surface {
		a.Surface[i] = -1
	}
	mound := s.mound + r.Float64()*1.5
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
			switch {
			case s.raked && y == top && x%3 == 0:
				slot = palette.Shade // a groove between raked ridges
			case y == top:
				slot = s.top
			case s.raked && (a.RimY-y)%2 == 0:
				slot = palette.Light
			}
			c.Set(x, y, g.Mat, slot, parts.DepthSoil)
		}
	}
	// granules on a jittered grid, so they never clump; 2 px each, so the
	// cleanup pass keeps granules of another material
	for y := a.RimY - 1; y > a.RimY-6 && !s.raked; y -= 2 {
		for x := l + r.IntN(3); x < rt-1; x += 3 {
			if gx := x + r.IntN(2); y > a.Surface[gx] && y > a.Surface[gx+1] {
				grain := grains[0]
				if len(grains) > 1 { // single-material soils keep their old seeds
					grain = parts.Choose(r, grains)
				}
				c.Set(gx, y, grain, s.slot, parts.DepthSoil)
				if grain != g.Mat {
					c.Set(gx+1, y, grain, s.slot-1, parts.DepthSoil)
				}
			}
		}
	}
	a.Base = image.Pt(a.PlantX, a.Surface[a.PlantX])
}
