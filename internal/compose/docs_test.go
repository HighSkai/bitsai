package compose

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/HighSkai/bitsai/internal/canvas"
	"github.com/HighSkai/bitsai/internal/palette"
	"github.com/HighSkai/bitsai/internal/parts"
)

// TestDocs renders every image the README shows, from the real generators:
//
//	BITSAI_DOCS=$PWD/docs go test ./internal/compose -run Docs
func TestDocs(t *testing.T) {
	dir := os.Getenv("BITSAI_DOCS")
	if dir == "" {
		t.Skip("set BITSAI_DOCS to the docs folder to render the README images")
	}
	d := docs{t, dir}
	types, styles := d.gallery(), d.styles()
	// the banner mixes tree types and bonsai styles
	d.save("hero.png", grid([]image.Image{types["japanese-maple"], styles["cascade"], types["cherry-blossom"],
		styles["forest"], types["weeping-willow"], styles["shari"]}, 6, 8))
	d.partGalleries()
	d.buildUp()
	d.ramps()
}

// a dark terminal, so trees look the way they do in one
var bg = color.RGBA{0x1e, 0x1e, 0x24, 255}

type docs struct {
	t   *testing.T
	dir string
}

// spec names a tree by option IDs and color names; empty fields take the defaults.
type spec struct{ top, color, pot, glaze, soil, trunk, bark, branches string }

func (s spec) tree(seed int) parts.Tree {
	or := func(v, def string) string {
		if v == "" {
			return def
		}
		return v
	}
	return parts.Tree{
		pick(0, or(s.pot, "classic-rectangle"), or(s.glaze, "celadon"), seed),
		pick(1, or(s.soil, "akadama"), "", seed),
		pick(2, or(s.trunk, "informal-upright"), or(s.bark, "pine bark"), seed),
		pick(3, or(s.branches, "classic-tiers"), "", seed),
		pick(4, or(s.top, "cloud-pads"), s.color, seed),
	}
}

// pick finds an option by ID and a color by its display name ("" = the first).
func pick(cat int, id, colorName string, seed int) parts.Pick {
	for o, opt := range Categories[cat].Options {
		if opt.ID != id {
			continue
		}
		for c, col := range opt.Colors {
			if name, _ := parts.Variant(col); name == colorName || colorName == "" {
				return parts.Pick{Option: o, Color: c, Seed: seed}
			}
		}
		if len(opt.Colors) == 0 {
			return parts.Pick{Option: o, Seed: seed}
		}
		panic("docs: no color " + colorName + " for " + id)
	}
	panic("docs: no option " + id)
}

// One tree per type, in a pairing that suits it.
var gallery = []spec{
	{top: "cloud-pads", color: "pine green", glaze: "unglazed brown"},
	{top: "juniper", color: "blue-green", pot: "hexagon", glaze: "slate", soil: "mountain-moss", bark: "juniper bark"},
	{top: "ficus", color: "variegated", pot: "round-bowl", glaze: "crackle white", bark: "ficus grey"},
	{top: "chinese-elm", color: "fresh green", pot: "shallow-oval", glaze: "ochre", soil: "mountain-moss", bark: "elm bark"},
	{top: "olive", color: "silver-green", glaze: "red clay", trunk: "slanting", bark: "maple grey"},
	{top: "fukien-tea", color: "dark leaf", pot: "round-bowl", glaze: "cobalt", soil: "mountain-moss", bark: "ficus grey"},
	{top: "japanese-maple", color: "crimson", pot: "gilded-rectangle", glaze: "matte black", soil: "mountain-moss", bark: "maple grey"},
	{top: "trident-maple", color: "autumn mix", glaze: "namako", bark: "maple grey"},
	{top: "ginkgo", color: "gold", glaze: "matte black", trunk: "formal-upright", bark: "elm bark"},
	{top: "beech", color: "copper", pot: "shallow-oval", glaze: "slate", soil: "mountain-moss", bark: "maple grey"},
	{top: "larch", color: "gold", pot: "round-bowl", glaze: "unglazed brown", trunk: "literati", branches: "sparse-literati"},
	{top: "cherry-blossom", color: "pale pink", pot: "painted-porcelain", glaze: "porcelain", soil: "mountain-moss", bark: "cherry bark"},
	{top: "weeping-cherry", color: "deep pink", pot: "square-cascade", glaze: "crackle white", soil: "mountain-moss", bark: "cherry bark", branches: "weeping"},
	{top: "weeping-willow", color: "willow green", pot: "round-cascade", glaze: "namako", soil: "mountain-moss", bark: "elm bark", branches: "weeping"},
	{top: "wisteria", color: "lilac", pot: "lotus", glaze: "ochre", bark: "elm bark"},
	{top: "azalea", color: "magenta", pot: "cloud-foot", soil: "mountain-moss", bark: "elm bark"},
	{top: "bougainvillea", color: "hot pink", glaze: "crackle white", trunk: "slanting", bark: "elm bark"},
	{top: "ume-plum", color: "pink", pot: "round-bowl", glaze: "slate", bark: "cherry bark"},
	{top: "jacaranda", color: "violet-blue", glaze: "ochre", bark: "maple grey", branches: "upswept"},
	{top: "crape-myrtle", color: "pink", pot: "shallow-oval", glaze: "cobalt", bark: "ficus grey"},
	{top: "crabapple", color: "red", bark: "elm bark"},
	{top: "persimmon", color: "persimmon", pot: "round-bowl", glaze: "slate", bark: "elm bark"},
	{top: "pomegranate", color: "red", glaze: "crackle white", trunk: "slanting"},
	{top: "pyracantha", color: "orange", glaze: "cobalt", bark: "elm bark", branches: "horizontal-shelves"},
	{top: "snow-pine", color: "pine green", pot: "drum", glaze: "matte black", soil: "snow", trunk: "formal-upright"},
	{top: "winter-bare", color: "red buds", pot: "shallow-oval", glaze: "crackle white", soil: "snow", bark: "birch"},
}

// One tree per bonsai style (the trunk row), with a seed that shows it well.
var styles = []struct {
	spec
	seed int
}{
	{spec{trunk: "informal-upright", top: "cloud-pads", color: "pine green", glaze: "unglazed brown"}, 7},
	{spec{trunk: "formal-upright", top: "cloud-pads", color: "dark pine", pot: "drum", glaze: "namako"}, 7},
	{spec{trunk: "slanting", top: "juniper", color: "blue-green", pot: "shallow-oval", glaze: "slate", soil: "mountain-moss", bark: "juniper bark"}, 7},
	{spec{trunk: "literati", top: "cloud-pads", color: "pine green", pot: "round-bowl", glaze: "crackle white", branches: "sparse-literati"}, 7},
	{spec{trunk: "cascade", top: "juniper", color: "emerald", pot: "square-cascade", glaze: "celadon", soil: "mountain-moss", bark: "juniper bark"}, 7},
	{spec{trunk: "semi-cascade", top: "azalea", color: "magenta", pot: "drum", glaze: "cobalt", soil: "mountain-moss", bark: "elm bark"}, 65},
	{spec{trunk: "broom", top: "chinese-elm", color: "fresh green", pot: "shallow-oval", glaze: "unglazed brown", soil: "mountain-moss", bark: "elm bark"}, 7},
	{spec{trunk: "windswept", top: "cloud-pads", color: "pine green", pot: "shallow-oval", glaze: "slate", branches: "horizontal-shelves"}, 7},
	{spec{trunk: "double-trunk", top: "japanese-maple", color: "crimson", pot: "gilded-rectangle", glaze: "matte black", soil: "mountain-moss", bark: "maple grey"}, 52},
	{spec{trunk: "multi-trunk", top: "trident-maple", color: "autumn mix", pot: "shallow-oval", glaze: "ochre", bark: "maple grey"}, 7},
	{spec{trunk: "forest", top: "beech", color: "fresh green", pot: "shallow-oval", glaze: "crackle white", soil: "mountain-moss", bark: "birch"}, 7},
	{spec{trunk: "raft", top: "juniper", color: "blue-green", glaze: "namako", soil: "mountain-moss", bark: "juniper bark"}, 7},
	{spec{trunk: "root-over-rock", top: "trident-maple", color: "fire", pot: "round-bowl", glaze: "celadon", soil: "mountain-moss", bark: "elm bark"}, 65},
	{spec{trunk: "shari", top: "juniper", color: "blue-green", pot: "hexagon", glaze: "unglazed brown", soil: "mountain-moss", bark: "juniper bark"}, 7},
}

var full = image.Rect(0, 0, 64, 64)

func (d docs) styles() map[string]image.Image {
	out := map[string]image.Image{}
	for _, s := range styles {
		c, _ := Compose(s.tree(s.seed), 64, 64)
		out[s.trunk] = tile(c, full, nil, 3, 2)
		d.save("styles/"+s.trunk+".png", out[s.trunk])
	}
	return out
}

func (d docs) gallery() map[string]image.Image {
	out := map[string]image.Image{}
	for i, s := range gallery {
		c, _ := Compose(s.tree(7+i*37), 64, 64) // a seed per tree, so trunks differ
		out[s.top] = tile(c, full, nil, 3, 2)
		d.save("types/"+s.top+".png", out[s.top])
	}
	return out
}

func (d docs) partGalleries() {
	potCrop := image.Rect(8, 34, 56, 64) // tall enough for the cascade pots
	// each part is shown as the tree stood once that part was stacked, so
	// foliage drawn later never hides it
	one := func(cat, upTo int, crop image.Rectangle, scale int, base spec) {
		for _, o := range Categories[cat].Options {
			s := base
			switch cat {
			case 0:
				s.pot = o.ID
				s.glaze, _ = parts.Variant(o.Colors[0]) // each pot in its own first color
			case 1:
				s.soil = o.ID
			case 3:
				s.branches = o.ID
			}
			d.save("parts/"+o.ID+".png", tile(stage(s.tree(7), upTo), crop, nil, scale, 2))
		}
	}
	one(0, 1, potCrop, 4, spec{soil: "mountain-moss"})
	one(1, 1, potCrop, 4, spec{pot: "shallow-oval", glaze: "slate"})
	one(3, 4, full, 3, spec{}) // branch styles show best by where they put the pads

	var glazes, barks []image.Image
	for _, g := range Categories[0].Options[0].Colors {
		glazes = append(glazes, tile(stage(spec{glaze: g}.tree(7), 1), image.Rect(14, 50, 50, 64), nil, 3, 1))
	}
	for _, b := range Categories[2].Options[0].Colors {
		barks = append(barks, tile(stage(spec{trunk: "formal-upright", bark: b}.tree(7), 2), image.Rect(22, 26, 42, 56), nil, 4, 1))
	}
	d.save("parts/glazes.png", grid(glazes, 6, 6))
	d.save("parts/barks.png", grid(barks, 7, 6))
}

// buildUp saves the tree after each part is stacked, plus a close-up that
// shows how the pixels pair up into terminal cells.
func (d docs) buildUp() {
	t := spec{top: "cherry-blossom", color: "pale pink", pot: "shallow-oval", soil: "mountain-moss", bark: "cherry bark"}.tree(7)
	for i, name := range []string{"1-pot", "2-soil", "3-trunk", "4-branches", "5-top"} {
		d.save("how/"+name+".png", tile(stage(t, i), full, nil, 3, 2))
	}
	// bare trunks of the styles that are more than one curve
	var trunks []image.Image
	for _, id := range []string{"cascade", "multi-trunk", "forest", "root-over-rock"} {
		for _, s := range styles {
			if s.trunk == id {
				trunks = append(trunks, tile(stage(s.tree(s.seed), 2), full, nil, 2, 2))
			}
		}
	}
	d.save("how/3-trunk-styles.png", grid(trunks, 2, 4))

	c, a := Compose(t, 64, 64)
	// close-up around the first pad, with lines between terminal cells: one
	// column wide and two pixels tall
	tip := a.Tips[0]
	x0, y0 := int(tip.SX)-10, int(tip.SY)-12
	x0, y0 = max(0, min(64-20, x0)), max(0, min(64-16, y0&^1))
	crop := image.Rect(x0, y0, x0+20, y0+16)
	img := tile(c, crop, nil, 16, 0)
	line := color.RGBA{0, 0, 0, 255}
	for x := 0; x <= crop.Dx(); x++ {
		draw.Draw(img, image.Rect(x*16, 0, x*16+1, img.Bounds().Dy()), &image.Uniform{line}, image.Point{}, draw.Src)
	}
	for y := 0; y <= crop.Dy(); y += 2 {
		draw.Draw(img, image.Rect(0, y*16, img.Bounds().Dx(), y*16+2), &image.Uniform{line}, image.Point{}, draw.Src)
	}
	d.save("how/half-block.png", img)
}

// ramps saves a few materials' ramps, darkest (outline) to lightest (highlight).
func (d docs) ramps() {
	names := []string{"pine foliage", "cherry blossom", "crimson", "gold", "willow green", "pine bark", "birch", "celadon", "cobalt", "akadama"}
	const sw, gap = 28, 4
	img := image.NewRGBA(image.Rect(0, 0, 6*(sw+gap)+gap, len(names)*(sw+gap)+gap))
	draw.Draw(img, img.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)
	for row, n := range names {
		r := palette.Mat(palette.ID(n))
		for s := palette.Outline; s <= palette.Highlight; s++ {
			x, y := gap+int(s-1)*(sw+gap), gap+row*(sw+gap)
			draw.Draw(img, image.Rect(x, y, x+sw, y+sw), &image.Uniform{r[s]}, image.Point{}, draw.Src)
		}
	}
	d.save("how/ramps.png", img)
}

// stage returns the tree as it stood once part was stacked.
func stage(t parts.Tree, part int) *canvas.Canvas {
	var at *canvas.Canvas
	compose(t, 64, 64, func(i int, c *canvas.Canvas) {
		if i == part { // the last try wins, as it does for the tree
			at = canvas.New(c.W, c.H)
			canvas.Composite(at, c)
		}
	})
	return at
}

// tile scales the pixels of c inside crop that keep accepts (nil keeps all)
// onto a dark tile with pad pixels of margin.
func tile(c *canvas.Canvas, crop image.Rectangle, keep func(int8) bool, scale, pad int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, (crop.Dx()+2*pad)*scale, (crop.Dy()+2*pad)*scale))
	draw.Draw(img, img.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)
	for y := crop.Min.Y; y < crop.Max.Y; y++ {
		for x := crop.Min.X; x < crop.Max.X; x++ {
			i := y*c.W + x
			if c.Slot[i] == 0 || (keep != nil && !keep(c.Depth[i])) {
				continue
			}
			px, py := x-crop.Min.X+pad, y-crop.Min.Y+pad
			draw.Draw(img, image.Rect(px*scale, py*scale, (px+1)*scale, (py+1)*scale), &image.Uniform{c.Px[i]}, image.Point{}, draw.Src)
		}
	}
	return img
}

// grid lays same-size images out in rows of cols, gap px apart, on a transparent page.
func grid(imgs []image.Image, cols, gap int) image.Image {
	b := imgs[0].Bounds()
	rows := (len(imgs) + cols - 1) / cols
	out := image.NewRGBA(image.Rect(0, 0, cols*(b.Dx()+gap)-gap, rows*(b.Dy()+gap)-gap))
	for i, im := range imgs {
		at := image.Pt((i%cols)*(b.Dx()+gap), (i/cols)*(b.Dy()+gap))
		draw.Draw(out, b.Add(at), im, image.Point{}, draw.Src)
	}
	return out
}

func (d docs) save(name string, img image.Image) {
	path := filepath.Join(d.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		d.t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		d.t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		d.t.Fatal(err)
	}
}
