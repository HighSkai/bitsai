// Package art holds the hand-drawn templates, embedded into the binary.
//
// A template is a text grid of ramp slots, one digit per pixel:
// 0 empty, 1 outline, 2 deep, 3 shade, 4 base, 5 light, 6 highlight, and
// 7, 8, 9 for the shade, base and highlight of an accent (gold, cobalt paint).
// Each row is "left middle right"; the middle repeats to stretch the sprite.
// A row with a single field does not stretch. A trailing "*" marks a row
// that may repeat or drop to fit a smaller or larger canvas.
package art

import (
	"embed"
	"strings"

	"github.com/HighSkai/bitsai/internal/canvas"
)

//go:embed *.txt
var files embed.FS

// Template loads a template by name. Templates ship inside the binary, so a
// malformed one is a build bug and panics on first use.
func Template(name string) canvas.Template {
	b, err := files.ReadFile(name + ".txt")
	if err != nil {
		panic(err)
	}
	var t canvas.Template
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' {
			continue
		}
		f := strings.Fields(line)
		stretch := f[len(f)-1] == "*"
		if stretch {
			f = f[:len(f)-1]
		}
		t.Stretch = append(t.Stretch, stretch)
		if len(f) == 1 {
			f = append(f, "", "")
		}
		if len(f) != 3 {
			panic("art: " + name + ": want left, middle and right slices in: " + line)
		}
		t.Left = append(t.Left, slots(name, f[0]))
		t.Mid = append(t.Mid, slots(name, f[1]))
		t.Right = append(t.Right, slots(name, f[2]))
	}
	return t
}

func slots(name, s string) []uint8 {
	out := make([]uint8, len(s))
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			panic("art: " + name + ": slot digits are 0-9, got " + s)
		}
		out[i] = s[i] - '0'
	}
	return out
}
