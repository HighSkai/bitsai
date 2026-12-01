// Package top draws the foliage pads on the branch tips.
package top

import "github.com/HighSkai/bitsai/internal/parts"

var Options = []parts.Option{
	{ID: "cloud-pads", Name: "Cloud Pads", Colors: []string{"pine foliage"}, Generate: cloudPads},
}
