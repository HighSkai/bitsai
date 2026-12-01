// Package branches grows branches from the trunk's sockets and hands pad tips to the top.
package branches

import "github.com/HighSkai/bitsai/internal/parts"

// Branches reuse the trunk's bark, so they have no color variants of their own.
var Options = []parts.Option{
	{ID: "classic-tiers", Name: "Classic Tiers", Generate: tiers{reach: 1, lift: 0.1, padW: 0.45, padH: 0.5, padAt: 0.68, upTo: 0.8}.generate},
	{ID: "horizontal-shelves", Name: "Horizontal Shelves", Generate: tiers{reach: 1.05, lift: 0.02, padW: 0.48, padH: 0.36, padAt: 0.7, upTo: 0.8}.generate},
	{ID: "upswept", Name: "Upswept", Generate: tiers{reach: 0.8, lift: 0.75, padW: 0.38, padH: 0.6, padAt: 0.72, upTo: 0.8}.generate},
	{ID: "weeping", Name: "Weeping", Generate: tiers{reach: 0.95, lift: -0.4, arch: 0.3, padW: 0.4, padH: 0.45, padAt: 0.8, upTo: 0.85}.generate},
	{ID: "sparse-literati", Name: "Sparse Literati", Generate: tiers{reach: 0.85, lift: 0.15, padW: 0.42, padH: 0.45, padAt: 0.7, from: 0.5, upTo: 0.85, most: 3}.generate},
}
