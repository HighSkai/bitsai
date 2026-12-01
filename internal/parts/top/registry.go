// Package top draws the foliage, which is what makes each tree type: pads of
// leaves, weeping strands or bare twigs, with blossoms, fruit or snow on top.
package top

import "github.com/HighSkai/bitsai/internal/parts"

// v in a style's color field means "the row's color variant".
const v = "*"

func opt(id, name string, s style, colors ...string) parts.Option {
	return parts.Option{ID: id, Name: name, Colors: colors, Generate: s.generate}
}

// Colors follow the species: flower and fruit colors from flowering-bonsai
// guides, autumn colors from growers' reports (trident maple turns red,
// orange or yellow; ginkgo gold; beech copper).
var Options = []parts.Option{
	// evergreens
	opt("cloud-pads", "Cloud Pads", style{leaf: v}, "pine green:pine foliage", "dark pine", "blue-green"),
	opt("juniper", "Juniper", style{leaf: v, round: true}, "blue-green", "sage", "emerald"),
	opt("ficus", "Ficus", style{leaf: v, round: true}, "glossy green", "variegated:glossy green+cream leaf"),
	opt("chinese-elm", "Chinese Elm", style{leaf: v, airy: true}, "fresh green", "olive green"),
	opt("olive", "Olive", style{leaf: v, airy: true, accent: sparkle, density: 0.06}, "silver-green", "sage"),
	opt("fukien-tea", "Fukien Tea", style{leaf: v, accent: flowers, accentOn: "blossom white", density: 0.03}, "dark leaf", "glossy green"),

	// autumn color
	opt("japanese-maple", "Japanese Maple", style{leaf: v, accent: sparkle, density: 0.05}, "crimson", "sunset orange", "burgundy", "spring green"),
	opt("trident-maple", "Trident Maple", style{leaf: v}, "autumn mix:crimson+sunset orange+gold", "fire:crimson+orange", "summer green"),
	opt("ginkgo", "Ginkgo", style{leaf: v, airy: true}, "gold", "summer green"),
	opt("beech", "Beech", style{leaf: v}, "copper", "gold", "fresh green"),
	opt("larch", "Larch", style{leaf: v, airy: true}, "gold", "spring green", "rust"),

	// flowering
	opt("cherry-blossom", "Cherry Blossom", style{leaf: v, accent: sparkle, density: 0.08}, "pale pink:cherry blossom", "deep pink", "white:blossom white"),
	opt("weeping-cherry", "Weeping Cherry", style{shape: weeping, leaf: v, hang: 0.35, accent: sparkle, density: 0.08}, "pale pink:cherry blossom", "deep pink", "white:blossom white"),
	opt("weeping-willow", "Weeping Willow", style{shape: weeping, leaf: v, hang: 0.5}, "willow green", "golden willow", "spring green"),
	opt("wisteria", "Wisteria", style{shape: weeping, leaf: "leaf green", strand: v, hang: 0.25}, "lilac", "violet", "white:blossom white"),
	opt("azalea", "Azalea", style{leaf: "dark leaf", accent: clusters, accentOn: v, density: 0.06}, "magenta", "coral", "red", "white:blossom white"),
	opt("bougainvillea", "Bougainvillea", style{leaf: "leaf green", accent: clusters, accentOn: v, density: 0.08}, "hot pink", "purple", "orange"),
	opt("ume-plum", "Ume Plum", style{shape: bare, accent: blossoms, accentOn: v, density: 0.35}, "pink:deep pink", "white:blossom white", "red"),
	opt("jacaranda", "Jacaranda", style{leaf: "fern green", airy: true, accent: clusters, accentOn: v, density: 0.07}, "violet-blue", "lilac"),
	opt("crape-myrtle", "Crape Myrtle", style{leaf: "leaf green", accent: clusters, accentOn: v, density: 0.05}, "pink:deep pink", "purple", "white:blossom white"),

	// fruiting
	opt("crabapple", "Crabapple", style{leaf: "leaf green", accent: fruit, accentOn: v, density: 0.025}, "red", "yellow"),
	opt("persimmon", "Persimmon", style{leaf: "summer green", airy: true, accent: fruit, accentOn: v, density: 0.03}, "persimmon", "orange"),
	opt("pomegranate", "Pomegranate", style{leaf: "glossy green", accent: fruit, accentOn: v, density: 0.02}, "red", "coral"),
	opt("pyracantha", "Pyracantha", style{leaf: "dark leaf", accent: flowers, accentOn: v, density: 0.08}, "orange", "red", "yellow"),

	// seasonal
	opt("snow-pine", "Snow Pine", style{leaf: v, accent: snowCaps, accentOn: "snow"}, "pine green:pine foliage", "dark pine"),
	opt("winter-bare", "Winter Bare", style{shape: bare, accent: buds, accentOn: v, density: 0.15}, "red buds", "green buds"),
}
