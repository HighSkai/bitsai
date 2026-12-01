// Command bitsai builds pixel-art bonsai in the terminal.
package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/HighSkai/bitsai/internal/compose"
	"github.com/HighSkai/bitsai/internal/export"
	"github.com/HighSkai/bitsai/internal/parts"
	"github.com/HighSkai/bitsai/internal/render"
	"github.com/HighSkai/bitsai/internal/sharecode"
	"github.com/HighSkai/bitsai/internal/tui"
)

const (
	version = "0.1.0"
	usage   = `bitsai ` + version + ` - pixel-art bonsai for your terminal

usage:
  bitsai                                          open the builder
  bitsai --seed <code>                            open the builder with that tree loaded
  bitsai random                                   print a random tree and its share code
  bitsai print --seed <code>                      print a tree and exit
  bitsai export --seed <code> --png tree.png [--scale 8]

flags:
  --compact    use the small 40×48 canvas (the builder switches by itself in small windows)
  --no-color   shapes only, no color (NO_COLOR is respected too)
`
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "bitsai:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) > 0 && (args[0] == "help" || args[0] == "-h" || args[0] == "--help") {
		fmt.Print(usage)
		return nil
	}
	cmd := "builder"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		cmd, args = args[0], args[1:]
	}
	if cmd != "builder" && cmd != "random" && cmd != "print" && cmd != "export" {
		return fmt.Errorf("unknown command %q\n\n%s", cmd, usage)
	}
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	code := fs.String("seed", "", "share code of the tree")
	noColor := fs.Bool("no-color", false, "print shapes only")
	compact := fs.Bool("compact", false, "use the small 40×48 canvas")
	out := fs.String("png", "", "PNG file to write")
	scale := fs.Int("scale", 8, "PNG pixels per tree pixel (1-64)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	mode := render.Detect(*noColor)

	var t *parts.Tree
	switch {
	case cmd == "random":
		r := compose.Random(rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())))
		t = &r
	case *code != "":
		d, err := sharecode.Decode(*code)
		if err != nil {
			return err
		}
		if err := compose.Validate(d); err != nil {
			return fmt.Errorf("%s: %w", *code, err)
		}
		t = &d
	case cmd != "builder":
		return fmt.Errorf("%s needs --seed <code>", cmd)
	}

	if cmd == "builder" {
		// the builder draws the preview in our own mode; tell Bubble Tea the
		// same so its own styling agrees
		profile := map[render.Mode]colorprofile.Profile{render.TrueColor: colorprofile.TrueColor, render.Color256: colorprofile.ANSI256, render.NoColor: colorprofile.ASCII}[mode]
		_, err := tea.NewProgram(tui.New(version, mode, t, *compact), tea.WithColorProfile(profile)).Run()
		return err
	}

	size := compose.Default
	if *compact {
		size = compose.Compact
	}
	c, _ := compose.Compose(*t, size.X, size.Y)

	if cmd != "export" {
		fmt.Print(render.ANSI(c.Crop(), mode))
		fmt.Println(sharecode.Encode(*t))
		return nil
	}
	if *out == "" {
		return fmt.Errorf("export needs --png <file>")
	}
	if *scale < 1 || *scale > 64 {
		return fmt.Errorf("--scale must be 1-64, got %d", *scale)
	}
	f, err := os.Create(*out)
	if err != nil {
		return err
	}
	if err := export.PNG(f, c, *scale); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
