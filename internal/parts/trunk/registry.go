// Package trunk draws the trunk and hands branch sockets and the apex to the branches.
package trunk

import "github.com/HighSkai/bitsai/internal/parts"

// Barks every trunk can wear, cycled with Tab.
var barks = []string{"pine bark", "juniper bark", "maple grey", "elm bark", "cherry bark", "birch", "ficus grey"}

// Shapes follow the classic styles: formal upright is straight with its first
// branch about a quarter up; informal upright curves in an S; slanting leans
// with its first branch opposite the lean; literati is tall, thin and bare
// until the top. Cascades hang over the rim, broom fans out into a dome,
// windswept grows every branch downwind, double and multi-trunk split at the
// base, forest and raft stand several trees in one pot, root over rock climbs
// a stone and shari bares a spiral of deadwood. New options go at the end so
// share codes keep their meaning.
var Options = []parts.Option{
	{ID: "informal-upright", Name: "Informal Upright", Colors: barks, Generate: style{height: 0.86, thick: 1, amp: 0.1, ts: []float64{0, 0.1, 0.3, 0.5, 0.68, 0.85, 1}}.generate},
	{ID: "formal-upright", Name: "Formal Upright", Colors: barks, Generate: style{height: 0.88, thick: 1, amp: 0.012, ts: []float64{0, 0.1, 0.25, 0.42, 0.58, 0.72, 0.86, 1}}.generate},
	{ID: "slanting", Name: "Slanting", Colors: barks, Generate: style{height: 0.84, thick: 1, amp: 0.04, lean: 0.4, ts: []float64{0, 0.1, 0.3, 0.5, 0.68, 0.85, 1}}.generate},
	{ID: "literati", Name: "Literati", Colors: barks, Generate: style{height: 0.95, thick: 0.6, amp: 0.07, ts: []float64{0, 0.12, 0.24, 0.36, 0.48, 0.6, 0.7, 0.8, 0.9, 1}, sockets: 0.55}.generate},
	{ID: "cascade", Name: "Cascade", Colors: barks, Generate: cascade{}.generate},
	{ID: "semi-cascade", Name: "Semi-Cascade", Colors: barks, Generate: cascade{semi: true}.generate},
	{ID: "broom", Name: "Broom", Colors: barks, Generate: broom{}.generate},
	{ID: "windswept", Name: "Windswept", Colors: barks, Generate: style{height: 0.8, thick: 0.9, amp: 0.05, lean: 0.55, ts: []float64{0, 0.1, 0.3, 0.5, 0.68, 0.85, 1}, wind: true}.generate},
	{ID: "double-trunk", Name: "Double Trunk", Colors: barks, Generate: clump{stems: 2}.generate},
	{ID: "multi-trunk", Name: "Multi-Trunk", Colors: barks, Generate: clump{}.generate},
	{ID: "forest", Name: "Forest", Colors: barks, Generate: grove{}.generate},
	{ID: "raft", Name: "Raft", Colors: barks, Generate: grove{raft: true}.generate},
	{ID: "root-over-rock", Name: "Root over Rock", Colors: barks, Generate: rock{}.generate},
	{ID: "shari", Name: "Shari", Colors: barks, Generate: style{height: 0.74, thick: 1, amp: 0.1, ts: []float64{0, 0.1, 0.3, 0.5, 0.68, 0.85, 1}, shari: true}.generate},
}
