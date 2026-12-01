package top

import (
	"cmp"
	"image"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/HighSkai/bitsai/internal/canvas"
	"github.com/HighSkai/bitsai/internal/palette"
	"github.com/HighSkai/bitsai/internal/parts"
)

type shape int

const (
	pads    shape = iota // cloud pads of leaf clumps
	weeping              // smaller pads trailing strands toward the soil
	bare                 // fans of twigs and no leaves
)

type accent int

const (
	noAccent accent = iota
	sparkle         // single bright leaves in the pad's own color
	flowers         // 2 px blossoms or berries
	clusters        // 5 px flower clusters
	fruit           // 2×2 fruit
	snowCaps        // snow along the top of every pad
	buds            // 1×2 buds beside bare twigs
	blossoms        // 2×2 blossoms beside bare twigs
)

// style is one tree type. Each color field names a material, or is v for the
// row's color variant; strand left empty uses the leaf colors.
type style struct {
	shape    shape
	leaf     string
	strand   string
	hang     float64 // longest weeping strand, as a share of tree height
	accent   accent
	accentOn string
	density  float64 // accents per pad pixel (per twig pixel when bare)
	airy     bool    // smaller, looser leaf clumps
	round    bool    // fuller, rounder puffs
}

func (s style) mats(field string, g *parts.Gen) []uint8 {
	if field == v || field == "" {
		return g.Mats
	}
	_, m := parts.Variant(field)
	return m
}

func (s style) generate(g *parts.Gen) {
	a, r := g.A, g.R
	leaf, acc := s.mats(s.leaf, g), s.mats(s.accentOn, g)
	strand := leaf
	if s.strand != "" {
		strand = s.mats(s.strand, g)
	}
	tips := slices.Clone(a.Tips)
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
		c := canvas.New(g.C.W, g.C.H)
		switch s.shape {
		case bare:
			twigs(c, t, a, r)
			s.sprinkle(c, t, acc, r)
		case weeping:
			t.H = math.Max(2, t.H*0.6)
			s.pad(c, t, leaf, r)
			s.sprinkle(c, t, acc, r)
			hangStrands(c, t, strand, a, r, s.hang*a.TreeH)
		default:
			s.pad(c, t, leaf, r)
			s.sprinkle(c, t, acc, r)
		}
		canvas.Composite(g.C, c)
	}
}

// pad builds a pad from leaf clumps: a full-width lower row, a narrower row on
// top and a crown. Each clump is lit from the top-left and the whole pad
// darkens toward its flat underside.
func (s style) pad(c *canvas.Canvas, t parts.Tip, mats []uint8, r *rand.Rand) {
	type clump struct {
		x, y, r float64
		mat     uint8
	}
	var cl []clump
	rc, spread, vary := math.Max(2, t.H*0.75), 1.3, 0.2
	switch {
	case s.airy:
		rc, spread, vary = math.Max(1.7, t.H*0.6), 1.45, 0.4
	case s.round:
		rc = math.Max(2, t.H*0.9)
	}
	// clumps sit at most `spread` radii apart, so neighbors always overlap
	row := func(cy, halfW, rad float64) {
		n := 1 + int(math.Ceil(2*halfW/(rad*spread)))
		for i := range n {
			u := 0.0
			if n > 1 {
				u = float64(i)/float64(n-1)*2 - 1
			}
			cl = append(cl, clump{t.X + u*halfW + r.Float64() - 0.5, cy + r.Float64()*0.8 - 0.4,
				rad * (1 - vary/2 + vary*r.Float64()), parts.Choose(r, mats)})
		}
	}
	halfW := math.Max(0, t.W-rc)
	row(t.Y+t.H*0.3, halfW, rc)
	row(t.Y-t.H*0.25, halfW*0.65, rc*0.95)
	row(t.Y-t.H*0.7, halfW*0.25, rc*0.8) // crown

	top, bottom := math.Inf(1), t.Y+t.H*0.75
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
				c.Set(x, y, k.mat, slot, t.Depth)
			}
		}
	}
	canvas.Outline(c)
}

// sprinkle stamps the style's accent inside the pad, never past its edge, so
// nothing ends up floating. Every stamp is at least 2 px, so the cleanup pass
// keeps it.
func (s style) sprinkle(c *canvas.Canvas, t parts.Tip, mats []uint8, r *rand.Rand) {
	if s.accent == noAccent {
		return
	}
	x0, x1 := int(t.X-t.W)-4, int(t.X+t.W)+4
	y0, y1 := int(t.Y-2*t.H)-4, int(t.Y+t.H)+4
	if s.shape == bare { // twigs reach further than the pad would
		y0 -= int(t.W) + 2
		x0, x1 = x0-2, x1+2
	}
	if s.accent == snowCaps {
		for x := x0; x <= x1; x++ {
			for y := y0; y <= y1; y++ {
				if c.Filled(x, y) {
					c.Set(x, y, mats[0], palette.Highlight, t.Depth)
					if c.SlotAt(x, y+1) > palette.Deep && r.IntN(3) > 0 {
						c.Set(x, y+1, mats[0], palette.Light, t.Depth)
					}
					break
				}
			}
		}
		return
	}
	if s.shape == bare {
		bloom(c, mats, s.accent, s.density, t.Depth, r)
		return
	}
	in := func(x, y int) bool { return c.SlotAt(x, y) >= palette.Shade }
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if !in(x, y) || r.Float64() >= s.density {
				continue
			}
			m := parts.Choose(r, mats)
			set := func(dx, dy int, slot uint8) { c.Set(x+dx, y+dy, m, slot, t.Depth) }
			switch s.accent {
			case sparkle:
				c.Restyle(x, y, palette.Highlight)
			case flowers:
				if in(x+1, y) {
					set(0, 0, palette.Highlight)
					set(1, 0, palette.Base)
				}
			case clusters:
				if in(x, y-1) && in(x-1, y) && in(x+1, y) && in(x, y+1) {
					set(0, 0, palette.Highlight)
					set(0, -1, palette.Light)
					set(-1, 0, palette.Light)
					set(1, 0, palette.Base)
					set(0, 1, palette.Shade)
				}
			case fruit:
				if in(x+1, y) && in(x, y+1) && in(x+1, y+1) {
					set(0, 0, palette.Highlight)
					set(1, 0, palette.Base)
					set(0, 1, palette.Base)
					set(1, 1, palette.Shade)
				}
			}
		}
	}
}

// hangStrands lets strands fall from the underside of a weeping pad, longest
// in the middle, drifting outward and stopping clear of the soil.
func hangStrands(c *canvas.Canvas, t parts.Tip, mats []uint8, a *parts.Anchors, r *rand.Rand, maxLen float64) {
	floor := min(a.RimY-3, a.Base.Y-3)
	side := 1
	if t.X < float64(a.Base.X) {
		side = -1
	}
	for x := int(t.X - t.W); x <= int(t.X+t.W); x += 1 + r.IntN(2) {
		top := -1
		for y := c.H - 1; y >= 0; y-- {
			if c.Filled(x, y) {
				top = y
				break
			}
		}
		if top < 0 {
			continue
		}
		u := math.Abs(float64(x)+0.5-t.X) / (t.W + 1)
		n := max(2, int(maxLen*(1-0.6*u)*(0.5+0.5*r.Float64())))
		m := parts.Choose(r, mats)
		for i := 1; i <= n && top+i <= floor; i++ {
			slot := palette.Light
			switch {
			case i > n*2/3:
				slot = palette.Shade
			case i%3 == 0:
				slot = palette.Base
			}
			if t.Back {
				slot--
			}
			c.Set(x+side*(i/7), top+i, m, slot, t.Depth)
		}
	}
}

// twigs fans fine 1 px twigs out of the branch end, each forking once.
func twigs(c *canvas.Canvas, t parts.Tip, a *parts.Anchors, r *rand.Rand) {
	side := 1.0
	if t.SX < float64(a.Base.X) {
		side = -1
	}
	n := 3 + r.IntN(3)
	for i := range n {
		u := (float64(i) + 0.5) / float64(n)
		ang := -math.Pi/2 + side*(u-0.3)*1.8 + (r.Float64()-0.5)*0.3
		l := t.W * (0.9 + 0.5*r.Float64())
		mx, my := t.SX+math.Cos(ang)*l*0.55, t.SY+math.Sin(ang)*l*0.55
		for _, fork := range []float64{-0.4, 0.3} {
			ex, ey := mx+math.Cos(ang+fork)*l*0.45, my+math.Sin(ang+fork)*l*0.45
			canvas.Tube(c, []canvas.P{{X: t.SX, Y: t.SY, R: 0.6}, {X: mx, Y: my, R: 0.5}, {X: ex, Y: ey, R: 0.5}}, a.Bark, t.Depth)
		}
	}
	canvas.Thin(c)
}

// bloom puts buds or blossoms beside bare twigs, on empty pixels only, so
// every twig stays whole and every bud touches one.
func bloom(c *canvas.Canvas, mats []uint8, kind accent, density float64, depth int8, r *rand.Rand) {
	var twig []image.Point
	for y := range c.H {
		for x := range c.W {
			if c.Filled(x, y) {
				twig = append(twig, image.Pt(x, y))
			}
		}
	}
	w := 1
	slots := [2][2]uint8{{palette.Highlight}, {palette.Base}} // [row][col]
	if kind == blossoms {
		w, slots = 2, [2][2]uint8{{palette.Highlight, palette.Light}, {palette.Base, palette.Shade}}
	}
	for _, p := range twig {
		if r.Float64() >= density {
			continue
		}
		m := parts.Choose(r, mats)
		// stamp positions (top-left corners) that touch the twig pixel
	try:
		for _, o := range []image.Point{{1, -1}, {-w, -1}, {0, -2}, {1, 0}} {
			for dy := range 2 {
				for dx := range w {
					if c.Filled(p.X+o.X+dx, p.Y+o.Y+dy) {
						continue try
					}
				}
			}
			for dy := range 2 {
				for dx := range w {
					c.Set(p.X+o.X+dx, p.Y+o.Y+dy, m, slots[dy][dx], depth)
				}
			}
			break
		}
	}
}
