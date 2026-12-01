// Package trunk draws the trunk and hands branch sockets and the apex to the branches.
package trunk

import "github.com/HighSkai/bitsai/internal/parts"

// Barks every trunk can wear, cycled with Tab.
var barks = []string{"pine bark", "juniper bark", "maple grey", "elm bark", "cherry bark", "birch", "ficus grey"}

// Shapes follow the classic styles: formal upright is straight with its first
// branch about a quarter up; informal upright curves in an S; slanting leans
// with its first branch opposite the lean; literati is tall, thin and bare
// until the top. New options go at the end so share codes keep their meaning.
var Options = []parts.Option{
	{ID: "informal-upright", Name: "Informal Upright", Colors: barks, Generate: style{height: 0.86, thick: 1, amp: 0.1, ts: []float64{0, 0.1, 0.3, 0.5, 0.68, 0.85, 1}}.generate},
	{ID: "formal-upright", Name: "Formal Upright", Colors: barks, Generate: style{height: 0.88, thick: 1, amp: 0.012, ts: []float64{0, 0.1, 0.25, 0.42, 0.58, 0.72, 0.86, 1}}.generate},
	{ID: "slanting", Name: "Slanting", Colors: barks, Generate: style{height: 0.84, thick: 1, amp: 0.04, lean: 0.4, ts: []float64{0, 0.1, 0.3, 0.5, 0.68, 0.85, 1}}.generate},
	{ID: "literati", Name: "Literati", Colors: barks, Generate: style{height: 0.95, thick: 0.6, amp: 0.07, ts: []float64{0, 0.12, 0.24, 0.36, 0.48, 0.6, 0.7, 0.8, 0.9, 1}, sockets: 0.55}.generate},
}
