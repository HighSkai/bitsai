// Package render prints a canvas with the half-block trick: each terminal
// cell shows two stacked pixels, so pixels come out roughly square.
package render

import (
	"fmt"
	"image/color"
	"os"
	"strings"

	"github.com/HighSkai/bitsai/internal/canvas"
	"github.com/HighSkai/bitsai/internal/palette"
)

type Mode int

const (
	TrueColor Mode = iota
	Color256
	NoColor
)

// Detect picks the richest mode the terminal advertises.
func Detect(noColor bool) Mode {
	if noColor || os.Getenv("NO_COLOR") != "" {
		return NoColor
	}
	// Windows Terminal does truecolor but does not set COLORTERM.
	if ct := os.Getenv("COLORTERM"); ct == "truecolor" || ct == "24bit" || os.Getenv("WT_SESSION") != "" {
		return TrueColor
	}
	return Color256
}

// ANSI renders c. Empty pixels stay transparent so the terminal background
// shows through; color escapes are only emitted when they change.
func ANSI(c *canvas.Canvas, m Mode) string {
	var b strings.Builder
	at := func(x, y int) color.RGBA {
		if y >= c.H {
			return color.RGBA{}
		}
		return c.Px[y*c.W+x]
	}
	code := func(layer int, col color.RGBA) string {
		if m == Color256 {
			return fmt.Sprintf("\x1b[%d;5;%dm", layer, palette.Xterm256(col))
		}
		return fmt.Sprintf("\x1b[%d;2;%d;%d;%dm", layer, col.R, col.G, col.B)
	}
	for y := 0; y < c.H; y += 2 {
		end := c.W
		for end > 0 && at(end-1, y).A == 0 && at(end-1, y+1).A == 0 {
			end--
		}
		fg, bg := "", ""
		setFG := func(s string) {
			if s != fg {
				b.WriteString(s)
				fg = s
			}
		}
		clearBG := func() {
			if bg != "" {
				b.WriteString("\x1b[49m")
				bg = ""
			}
		}
		for x := 0; x < end; x++ {
			top, bot := at(x, y), at(x, y+1)
			if m == NoColor {
				b.WriteString([]string{" ", "▀", "▄", "█"}[btoi(top.A != 0)+2*btoi(bot.A != 0)])
				continue
			}
			switch {
			case top.A == 0 && bot.A == 0:
				clearBG()
				b.WriteByte(' ')
			case bot.A == 0:
				setFG(code(38, top))
				clearBG()
				b.WriteString("▀")
			case top.A == 0:
				setFG(code(38, bot))
				clearBG()
				b.WriteString("▄")
			default:
				setFG(code(38, top))
				if s := code(48, bot); s != bg {
					b.WriteString(s)
					bg = s
				}
				b.WriteString("▀")
			}
		}
		if fg != "" || bg != "" {
			b.WriteString("\x1b[0m")
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func btoi(v bool) int {
	if v {
		return 1
	}
	return 0
}
