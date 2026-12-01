// Package pot draws the pot, which sets the size budget for everything above it.
package pot

import (
	"github.com/HighSkai/bitsai/art"
	"github.com/HighSkai/bitsai/internal/parts"
)

// Glazes every pot comes in, cycled with Tab. New ones go at the end so share
// codes keep their meaning.
var glazes = []string{
	"celadon", "unglazed brown", "cobalt", "red clay", "purple clay", "namako",
	"oxblood", "matte black", "crackle white", "ochre", "moss glaze", "slate",
}

var Options = []parts.Option{
	{ID: "classic-rectangle", Name: "Classic Rectangle", Colors: glazes, Generate: style{art: art.Template("pot_classic_rectangle"), min: 30, max: 36}.generate},
	{ID: "shallow-oval", Name: "Shallow Oval", Colors: glazes, Generate: style{art: art.Template("pot_shallow_oval"), min: 32, max: 38}.generate},
	{ID: "round-bowl", Name: "Round Bowl", Colors: glazes, Generate: style{art: art.Template("pot_round_bowl"), min: 26, max: 32, center: true}.generate},
}
