// Package branches grows branches from the trunk's sockets and hands pad tips to the top.
package branches

import "github.com/HighSkai/bitsai/internal/parts"

// Branches reuse the trunk's bark, so they have no color variants of their own.
var Options = []parts.Option{
	{ID: "classic-tiers", Name: "Classic Tiers", Generate: classicTiers},
}
