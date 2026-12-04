// Package soil draws the top dressing and measures the surface the trunk stands on.
package soil

import (
	"github.com/HighSkai/bitsai/internal/palette"
	"github.com/HighSkai/bitsai/internal/parts"
)

// Display trees are topped with moss, grit, gravel or plain bonsai soil, and
// moss can carry fallen leaves, petals or tiny flowers. New options go at the
// end so share codes keep their meaning.
var Options = []parts.Option{
	{ID: "akadama", Name: "Akadama", Colors: []string{"akadama"}, Generate: style{mound: 1, top: palette.Shade, slot: palette.Light}.generate},
	{ID: "mountain-moss", Name: "Mountain Moss", Colors: []string{"moss", "deep moss"}, Generate: style{mound: 2, top: palette.Light, slot: palette.Highlight}.generate},
	{ID: "lava-rock", Name: "Lava Rock", Colors: []string{"lava"}, Generate: style{mound: 1, top: palette.Shade, slot: palette.Highlight}.generate},
	{ID: "pumice-mix", Name: "Pumice Mix", Colors: []string{"akadama"}, Generate: style{mound: 1, top: palette.Shade, grain: "pumice", slot: palette.Light}.generate},
	{ID: "snow", Name: "Snow", Colors: []string{"snow"}, Generate: style{mound: 2.5, top: palette.Highlight, slot: palette.Base}.generate},
	{ID: "kanuma", Name: "Kanuma", Colors: []string{"kanuma", "kiryu"}, Generate: style{mound: 1, top: palette.Shade, slot: palette.Light}.generate},
	{ID: "river-gravel", Name: "River Gravel", Colors: []string{"gravel"}, Generate: style{mound: 1, top: palette.Shade, grain: "pumice+slate+lava", slot: palette.Light}.generate},
	{ID: "raked-gravel", Name: "Raked Gravel", Colors: []string{"white gravel", "sand", "gravel"}, Generate: style{mound: 0, top: palette.Highlight, raked: true}.generate},
	{ID: "sand", Name: "Sand", Colors: []string{"sand"}, Generate: style{mound: 0.5, top: palette.Light, slot: palette.Highlight}.generate},
	{ID: "bark-mulch", Name: "Bark Mulch", Colors: []string{"bark chips"}, Generate: style{mound: 1.5, top: palette.Shade, slot: palette.Highlight}.generate},
	{ID: "potting-mix", Name: "Potting Mix", Colors: []string{"compost"}, Generate: style{mound: 1.5, top: palette.Shade, grain: "blossom white", slot: palette.Light}.generate},
	{ID: "fallen-leaves", Name: "Fallen Leaves", Colors: []string{"moss", "deep moss"}, Generate: style{mound: 2, top: palette.Light, grain: "crimson+gold+sunset orange", slot: palette.Base}.generate},
	{ID: "fallen-petals", Name: "Fallen Petals", Colors: []string{"moss", "deep moss"}, Generate: style{mound: 2, top: palette.Light, grain: "cherry blossom+blossom white", slot: palette.Light}.generate},
	{ID: "flowering-moss", Name: "Flowering Moss", Colors: []string{"moss", "deep moss"}, Generate: style{mound: 2, top: palette.Light, grain: "blossom white+yellow", slot: palette.Highlight}.generate},
}
