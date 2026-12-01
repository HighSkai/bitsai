// Package parts defines what every part generator shares: the anchors each
// part measures for the next one, and the option type each category lists.
package parts

import (
	"image"
	"math"
	"math/rand/v2"
	"strings"

	"github.com/HighSkai/bitsai/internal/canvas"
	"github.com/HighSkai/bitsai/internal/palette"
)

// Draw order, back to front.
const (
	DepthShadow     int8 = 0
	DepthPot        int8 = 10
	DepthSoil       int8 = 12
	DepthRock       int8 = 15
	DepthBackBranch int8 = 20
	DepthBackPad    int8 = 22
	DepthBranch     int8 = 25
	DepthTrunk      int8 = 30
	DepthPad        int8 = 40
)

// Pick is one row's choice: option, color variant and variation seed (0–1023).
type Pick struct{ Option, Color, Seed int }

// Tree is the five rows, bottom up: pot, soil, trunk, branches, top.
type Tree [5]Pick

type Socket struct {
	X, Y  float64 // on the trunk's centerline
	Side  int     // -1 left, +1 right, 0 back
	Thick float64 // trunk radius there
	T     float64 // height along its stem: 0 at the base, 1 at the apex
	Scale float64 // its stem's size, as a share of the main stem's
}

// Crown is the top of a stem, where the branches put a pad W px to each side.
type Crown struct{ X, Y, W float64 }

type Tip struct {
	X, Y, W, H float64 // pad center and half-size
	SX, SY     float64 // a point on the branch under the pad, where twigs and leaves attach
	Depth      int8
	Back       bool // behind the trunk: drawn one ramp step darker
}

type Anchors struct {
	// from the pot
	RimY, OpenL, OpenR, PlantX int
	PotL, PotR, PotH           int
	// from the soil
	Surface []int // top soil row per x, -1 where there is none
	Base    image.Point
	// from the trunk
	Sockets []Socket
	Crowns  []Crown // one per stem
	TreeH   float64 // height budget from the soil to the top of the foliage
	Bark    uint8   // material the branches reuse
	Drop    int     // cascades: the lowest row foliage may hang to beside the pot; 0 keeps it above the rim
	// from the branches
	Tips []Tip
}

// Ground is the soil surface row at x, or the trunk base row where there is no soil.
func (a *Anchors) Ground(x int) int {
	if x >= 0 && x < len(a.Surface) && a.Surface[x] >= 0 {
		return a.Surface[x]
	}
	return a.Base.Y
}

// Floor is the lowest row foliage may reach at column x: three rows clear of
// the soil and rim over the pot, or down to Drop beside it.
func (a *Anchors) Floor(x int) int {
	if a.Drop == 0 || (x >= a.PotL-1 && x <= a.PotR+1) {
		return min(a.RimY, a.Base.Y) - 3
	}
	return a.Drop
}

// FloorOver is the highest Floor across columns x0 to x1.
func (a *Anchors) FloorOver(x0, x1 float64) float64 {
	f := math.Inf(1)
	for x := int(math.Floor(x0)); x <= int(math.Ceil(x1)); x++ {
		f = math.Min(f, float64(a.Floor(x)))
	}
	return f
}

type Gen struct {
	C      *canvas.Canvas // this part's own layer
	A      *Anchors
	R      *rand.Rand
	Mat    uint8   // the chosen color variant's first material
	Mats   []uint8 // all of the variant's materials
	Budget float64 // shrinks when the tree would leave the canvas
}

type Option struct {
	ID, Name string
	// Colors are the variants cycled with Tab: a material name, or
	// "name:mat+mat" to mix several. Empty means inherit from the part below.
	Colors   []string
	Generate func(g *Gen)
}

// Variant splits a color variant into its display name and materials.
func Variant(s string) (string, []uint8) {
	name, list, ok := strings.Cut(s, ":")
	if !ok {
		list = s
	}
	var ids []uint8
	for _, m := range strings.Split(list, "+") {
		ids = append(ids, palette.ID(m))
	}
	return name, ids
}

// Choose returns one of mats at random.
func Choose(r *rand.Rand, mats []uint8) uint8 { return mats[r.IntN(len(mats))] }
