// Package soil draws the top dressing and measures the surface the trunk stands on.
package soil

import "github.com/HighSkai/bitsai/internal/parts"

var Options = []parts.Option{
	{ID: "akadama", Name: "Akadama", Colors: []string{"akadama"}, Generate: akadama},
}
