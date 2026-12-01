package render

import (
	"image/color"
	"testing"

	"github.com/HighSkai/bitsai/internal/canvas"
)

// fixture covers every cell case: top only, a repeat, bottom only, both,
// empty, and a fully empty second line.
//
//	A A . A . A
//	. . B B . .
//	(two empty rows)
func fixture() *canvas.Canvas {
	a, b := color.RGBA{1, 2, 3, 255}, color.RGBA{4, 5, 6, 255}
	c := canvas.New(6, 4)
	for _, x := range []int{0, 1, 3, 5} {
		c.Px[x] = a
	}
	c.Px[6+2], c.Px[6+3] = b, b
	return c
}

func TestGolden(t *testing.T) {
	for _, tc := range []struct {
		mode Mode
		want string
	}{
		{TrueColor, "\x1b[38;2;1;2;3m▀▀\x1b[38;2;4;5;6m▄\x1b[38;2;1;2;3m\x1b[48;2;4;5;6m▀\x1b[49m ▀\x1b[0m\n\n"},
		// (1,2,3) maps to xterm 16, (4,5,6) to 232
		{Color256, "\x1b[38;5;16m▀▀\x1b[38;5;232m▄\x1b[38;5;16m\x1b[48;5;232m▀\x1b[49m ▀\x1b[0m\n\n"},
		{NoColor, "▀▀▄█ ▀\n\n"},
	} {
		if got := ANSI(fixture(), tc.mode); got != tc.want {
			t.Errorf("mode %d:\n got %q\nwant %q", tc.mode, got, tc.want)
		}
	}
}
