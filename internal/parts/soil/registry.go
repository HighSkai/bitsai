// Package soil draws the top dressing and measures the surface the trunk stands on.
package soil

import (
	"github.com/HighSkai/bitsai/internal/palette"
	"github.com/HighSkai/bitsai/internal/parts"
)

// Display trees are topped with moss, lava, or plain bonsai soil.
var Options = []parts.Option{
	{ID: "akadama", Name: "Akadama", Colors: []string{"akadama"}, Generate: style{mound: 1, top: palette.Shade, slot: palette.Light}.generate},
	{ID: "mountain-moss", Name: "Mountain Moss", Colors: []string{"moss", "deep moss"}, Generate: style{mound: 2, top: palette.Light, slot: palette.Highlight}.generate},
	{ID: "lava-rock", Name: "Lava Rock", Colors: []string{"lava"}, Generate: style{mound: 1, top: palette.Shade, slot: palette.Highlight}.generate},
	{ID: "pumice-mix", Name: "Pumice Mix", Colors: []string{"akadama"}, Generate: style{mound: 1, top: palette.Shade, grain: "pumice", slot: palette.Light}.generate},
	{ID: "snow", Name: "Snow", Colors: []string{"snow"}, Generate: style{mound: 2.5, top: palette.Highlight, slot: palette.Base}.generate},
}
