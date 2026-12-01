package compose

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math/rand/v2"
	"os"
	"testing"

	"github.com/HighSkai/bitsai/internal/canvas"
	"github.com/HighSkai/bitsai/internal/palette"
	"github.com/HighSkai/bitsai/internal/parts"
)

// TestArtLint composes 1,000 random trees per canvas size and checks that each
// one fits: nothing leaves the canvas, the trunk stands on the soil, every
// foliage pixel connects through branches to the trunk, and no pad covers the rim.
func TestArtLint(t *testing.T) {
	for _, size := range []image.Point{Default, Compact} {
		r := rand.New(rand.NewPCG(1, 2))
		for range 1000 {
			tree := Random(r)
			c, a := Compose(tree, size.X, size.Y)
			if err := lint(tree, c, a); err != nil {
				t.Errorf("%v %+v: %v", size, tree, err)
			}
		}
	}
}

func lint(t parts.Tree, c *canvas.Canvas, a *parts.Anchors) error {
	if c.Clipped {
		return fmt.Errorf("tree leaves the canvas")
	}
	mat := func(row int) uint8 {
		o := Categories[row].Options[t[row].Option]
		return palette.ID(o.Colors[t[row].Color])
	}
	potM, soilM, bark, leaf := mat(0), mat(1), mat(2), mat(4)
	at := func(x, y int) uint8 {
		if !c.Filled(x, y) {
			return 0
		}
		return c.Mat[y*c.W+x]
	}

	// trunk base: the lowest bark pixel under the trunk sits on soil or pot
	bx, by := a.Base.X, -1
	for y := 0; y < c.H; y++ {
		if at(bx, y) == bark {
			by = y
		}
	}
	if by < 0 {
		return fmt.Errorf("no trunk at the planting point x=%d", bx)
	}
	if m := at(bx, by+1); m != soilM && m != potM {
		return fmt.Errorf("trunk base at (%d,%d) is not on the soil", bx, by)
	}

	// flood from the trunk base through bark and foliage
	seen := make([]bool, len(c.Slot))
	stack := []image.Point{{bx, by}}
	seen[by*c.W+bx] = true
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				x, y := p.X+dx, p.Y+dy
				if m := at(x, y); (m == bark || m == leaf) && !seen[y*c.W+x] {
					seen[y*c.W+x] = true
					stack = append(stack, image.Pt(x, y))
				}
			}
		}
	}
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			if at(x, y) != leaf {
				continue
			}
			if !seen[y*c.W+x] {
				return fmt.Errorf("floating foliage at (%d,%d)", x, y)
			}
			if y >= a.RimY && x >= a.PotL && x <= a.PotR {
				return fmt.Errorf("foliage covers the pot rim at (%d,%d)", x, y)
			}
		}
	}
	return nil
}

// TestSheet writes a contact sheet of random trees for art review
// (BITSAI_SHEET_COMPACT=1 for the compact canvas):
//
//	BITSAI_SHEET=sheet.png go test ./internal/compose -run Sheet
func TestSheet(t *testing.T) {
	path := os.Getenv("BITSAI_SHEET")
	if path == "" {
		t.Skip("set BITSAI_SHEET to write a contact sheet")
	}
	size := Default
	if os.Getenv("BITSAI_SHEET_COMPACT") != "" {
		size = Compact
	}
	const cols, rows, scale, gap = 4, 3, 4, 4
	cw, ch := (size.X+gap)*scale, (size.Y+gap)*scale
	img := image.NewRGBA(image.Rect(0, 0, cols*cw, rows*ch))
	bgs := []color.RGBA{{0x1e, 0x1e, 0x24, 255}, {0xe8, 0xe4, 0xda, 255}} // dark and light terminals
	for i := range cols * rows {
		c, _ := Compose(Random(rand.New(rand.NewPCG(uint64(i), 0))), size.X, size.Y)
		ox, oy := (i%cols)*cw, (i/cols)*ch
		for y := range ch {
			for x := range cw {
				px, py := x/scale-gap/2, y/scale-gap/2
				col := bgs[(i+i/cols)%2]
				if c.In(px, py) && c.Px[py*c.W+px].A != 0 {
					col = c.Px[py*c.W+px]
				}
				img.SetRGBA(ox+x, oy+y, col)
			}
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
