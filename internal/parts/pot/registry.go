// Package pot draws the pot, which sets the size budget for everything above it.
package pot

import (
	"github.com/HighSkai/bitsai/art"
	"github.com/HighSkai/bitsai/internal/parts"
)

// Glazes every plain pot comes in, cycled with Tab. New ones go at the end so
// share codes keep their meaning.
var glazes = []string{
	"celadon", "unglazed brown", "cobalt", "red clay", "purple clay", "namako",
	"oxblood", "matte black", "crackle white", "ochre", "moss glaze", "slate",
}

func pot(id, name string, s style, colors []string) parts.Option {
	return parts.Option{ID: id, Name: name, Colors: colors, Generate: s.generate}
}

// Shapes follow bonsai practice: rectangles and ovals plant at the 1/3 point,
// round pots at the center, and cascade pots are two to three times taller
// than wide. New options go at the end so share codes keep their meaning.
var Options = []parts.Option{
	pot("classic-rectangle", "Classic Rectangle", style{art: art.Template("pot_classic_rectangle"), min: 30, max: 36}, glazes),
	pot("shallow-oval", "Shallow Oval", style{art: art.Template("pot_shallow_oval"), min: 32, max: 38}, glazes),
	pot("round-bowl", "Round Bowl", style{art: art.Template("pot_round_bowl"), min: 26, max: 32, center: true}, glazes),
	pot("drum", "Drum", style{art: art.Template("pot_drum"), min: 24, max: 30, center: true}, glazes),
	pot("hexagon", "Hexagon", style{art: art.Template("pot_hexagon"), min: 26, max: 32, center: true}, glazes),
	pot("square-cascade", "Square Cascade", style{art: art.Template("pot_square_cascade"), min: 16, max: 20, rows: 22, center: true}, glazes),
	pot("round-cascade", "Round Cascade", style{art: art.Template("pot_round_cascade"), min: 16, max: 20, rows: 20, center: true}, glazes),

	// fancy pots
	pot("lotus", "Lotus", style{art: art.Template("pot_lotus"), min: 26, max: 32, center: true}, glazes),
	pot("cloud-foot", "Cloud-Foot", style{art: art.Template("pot_cloud_foot"), min: 30, max: 36}, glazes),
	pot("painted-porcelain", "Painted Porcelain", style{art: art.Template("pot_painted_porcelain"), min: 26, max: 32, center: true, accent: "cobalt"},
		[]string{"porcelain", "celadon", "crackle white"}),
	pot("gilded-rectangle", "Gilded Rectangle", style{art: art.Template("pot_gilded_rectangle"), min: 30, max: 36, accent: "gold"},
		[]string{"matte black", "oxblood", "cobalt", "namako", "celadon"}),
}
