// Package compose runs the five part generators bottom up, handing each one
// the anchors the parts below it measured, and stacks their layers.
package compose

import (
	"fmt"
	"image"
	"math/rand/v2"

	"github.com/HighSkai/bitsai/internal/canvas"
	"github.com/HighSkai/bitsai/internal/parts"
	"github.com/HighSkai/bitsai/internal/parts/branches"
	"github.com/HighSkai/bitsai/internal/parts/pot"
	"github.com/HighSkai/bitsai/internal/parts/soil"
	"github.com/HighSkai/bitsai/internal/parts/top"
	"github.com/HighSkai/bitsai/internal/parts/trunk"
)

type Category struct {
	Name    string
	Options []parts.Option
}

var Categories = [5]Category{
	{"pot", pot.Options},
	{"soil", soil.Options},
	{"trunk", trunk.Options},
	{"branches", branches.Options},
	{"top", top.Options},
}

const MaxSeed = 1023

// Canvas sizes in pixels: the default preview, and the compact one for small windows.
var (
	Default = image.Pt(64, 64)
	Compact = image.Pt(40, 48)
)

// Compose draws t on a w×h canvas. If the tree would leave the canvas, it is
// regrown with a smaller height budget instead of clipped, up to three tries.
func Compose(t parts.Tree, w, h int) (*canvas.Canvas, *parts.Anchors) {
	return compose(t, w, h, nil)
}

// compose is Compose with an optional stage hook that sees the canvas after
// each part is stacked; the README's build-up images use it.
func compose(t parts.Tree, w, h int, stage func(part int, c *canvas.Canvas)) (*canvas.Canvas, *parts.Anchors) {
	budget := 1.0
	for try := 1; ; try++ {
		out, a := canvas.New(w, h), &parts.Anchors{}
		for i, p := range t {
			opt := Categories[i].Options[p.Option]
			// each part's randomness depends only on its own row, so changing
			// the pot keeps the same tree, re-fitted to the new anchors
			g := &parts.Gen{C: canvas.New(w, h), A: a, Budget: budget,
				R: rand.New(rand.NewPCG(uint64(p.Seed), uint64(i)<<8|uint64(p.Option)))}
			if len(opt.Colors) > 0 {
				_, g.Mats = parts.Variant(opt.Colors[p.Color])
				g.Mat = g.Mats[0]
			}
			opt.Generate(g)
			canvas.Composite(out, g.C)
			if stage != nil {
				stage(i, out)
			}
		}
		if !out.Clipped || try == 3 {
			canvas.Despeckle(out)
			return out, a
		}
		budget *= 0.8
	}
}

// Validate checks a tree that came from outside (a share code) before it is drawn.
func Validate(t parts.Tree) error {
	for i, p := range t {
		cat := Categories[i]
		if p.Option < 0 || p.Option >= len(cat.Options) {
			return fmt.Errorf("%s option %d does not exist (have %d)", cat.Name, p.Option+1, len(cat.Options))
		}
		if n := max(1, len(cat.Options[p.Option].Colors)); p.Color < 0 || p.Color >= n {
			return fmt.Errorf("%s color %d does not exist (have %d)", cat.Name, p.Color+1, n)
		}
		if p.Seed < 0 || p.Seed > MaxSeed {
			return fmt.Errorf("%s seed %d is out of range", cat.Name, p.Seed)
		}
	}
	return nil
}

// Random picks every row uniformly. Harmony weights come with Randomize (phase 6).
func Random(r *rand.Rand) parts.Tree {
	var t parts.Tree
	for i, cat := range Categories {
		o := r.IntN(len(cat.Options))
		t[i] = parts.Pick{Option: o, Color: r.IntN(max(1, len(cat.Options[o].Colors))), Seed: r.IntN(MaxSeed + 1)}
	}
	return t
}
