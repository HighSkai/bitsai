// Package pot draws the pot, which sets the size budget for everything above it.
package pot

import "github.com/HighSkai/bitsai/internal/parts"

var Options = []parts.Option{
	{ID: "classic-rectangle", Name: "Classic Rectangle", Colors: []string{"celadon", "unglazed brown", "cobalt"}, Generate: classicRectangle},
}
