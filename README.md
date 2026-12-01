<div align="center">

# bitsai

**Build pixel-art bonsai in your terminal.**

Pick a pot, soil, trunk, branch style and foliage, and a 16-bit tree redraws on every keypress.

[![Go Reference](https://pkg.go.dev/badge/github.com/HighSkai/bitsai.svg)](https://pkg.go.dev/github.com/HighSkai/bitsai)
[![Go 1.26+](https://img.shields.io/badge/go-1.26%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/dl/)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
![Status: early development](https://img.shields.io/badge/status-early%20development-orange)

<img src="docs/trees.png" alt="Twelve generated bonsai trees in blue, celadon and brown pots, shown on alternating dark and light backgrounds" width="760">

<sub>Twelve random trees on dark and light backgrounds. Empty pixels are transparent, so your terminal's own background shows through.</sub>

</div>

---

## Highlights

- **Pixels, not letters.** Every terminal cell draws two square pixels with the `▀` half-block in full color, so trees read like pixel art rather than `#` and `&` characters.
- **Bonsai a grower would recognize.** Styles follow real bonsai practice: the informal upright trunk curves in an S with a branch on the outside of each bend, branches step shorter going up, and the pot is about two thirds as long as the tree is tall.
- **Hand-made look.** Parts start from hand-drawn templates and hand-tuned color ramps with one light source at the top-left. A cleanup pass removes stray pixels and stair-step corners, so trees look drawn, not generated.
- **Parts always fit.** Each part hands measured anchor points to the next: pot rim, soil surface, branch sockets, pad tips. Any combination composes without floating or clipping.
- **Reproducible.** Every tree has a share code like `BTS-203HC-02W00-9T008-H01ST` that rebuilds it exactly.
- **Fits your terminal.** Truecolor where the terminal supports it, a 256-color fallback otherwise, and a compact preview that kicks in automatically in small windows.

## Installation

Requires [Go 1.26 or newer](https://go.dev/dl/).

```sh
go install github.com/HighSkai/bitsai/cmd/bitsai@latest
```

Or build from source:

```sh
git clone https://github.com/HighSkai/bitsai.git
cd bitsai
go build ./cmd/bitsai
```

For the best results, use a terminal with truecolor support, such as Windows Terminal, iTerm2, kitty, WezTerm or Alacritty.

## Usage

```text
bitsai                                   open the builder
bitsai --seed <code>                     open the builder with that tree loaded
bitsai random                            print a random tree and its share code
bitsai print --seed <code>               print a tree and exit (handy as a shell greeting)
bitsai export --seed <code> --png tree.png [--scale 8]

flags:
  --compact    use the small 40×48 canvas
  --no-color   shapes only, no color (NO_COLOR is respected too)
```

### The builder

The live preview sits on the left and the five part rows on the right. All five rows are always on screen.

| Key | Action |
| --- | --- |
| `←` `→` or `h` `l` | Previous / next option in the focused row |
| `↑` `↓` or `k` `j` | Move between rows |
| `Enter` | Confirm the row and move to the next one |
| `Esc` | Go back one row; on the first row, ask before quitting |
| `r` | Re-roll a fresh variation of the same option |
| `Tab` / `Shift+Tab` | Next / previous color variant |
| `q` or `Ctrl+C` | Quit |

The full-size preview needs a window of about 113 × 35. Smaller windows, down to about 89 × 27, get the compact preview instead.

### Share codes

A share code packs the option, color variant and variation seed of all five rows into 20 characters. Codes ignore case and dashes, and read `I`/`L` as `1` and `O` as `0`, so they survive being typed by hand.

```sh
bitsai print --seed BTS-203HC-02W00-9T008-H01ST
```

## How it works

Parts are generated bottom up. Each one draws its own layer and hands measured anchors to the next:

```mermaid
flowchart LR
    Pot -- "rim, opening, planting point" --> Soil
    Soil -- "surface, trunk base" --> Trunk
    Trunk -- "sockets, apex, height budget" --> Branches
    Branches -- "pad tips" --> Top
    Top --> Compose["Compose: stack layers by depth, clean up"]
    Compose --> Render["Render: half-block ANSI or PNG"]
```

- **Fit rules.** The pot sets the budget: tree height is about 1.5× the pot's length, the trunk is as thick as the pot is deep, and rectangles plant at the one-third point. If a tree would leave the canvas, it is regrown smaller instead of clipped.
- **Shading.** Every material has a five-step color ramp plus an outline color, hue-shifted toward yellow in the lights and blue-purple in the darks. Trunks get cylinder shading, pads are lit on top and dark underneath, and back branches are drawn one step darker for depth without perspective.
- **Templates.** Pots are drawn by hand as grids of ramp slots in [`art/`](art). One template works with every glaze, and its middle column and marked rows stretch to fit any size.
- **Art lint.** The test suite composes 1,000 random trees at each canvas size and checks that nothing leaves the canvas, the trunk stands on the soil, every pad connects to the trunk, and no foliage covers the pot rim.

## Roadmap

bitsai is in early development. The engine is complete end to end with one option per part; most of the remaining work is art.

| Status | Milestone |
| :---: | --- |
| ✅ | Pixel canvas, half-block renderer, 256-color fallback |
| ✅ | Color ramps, stretchable hand-drawn templates |
| ✅ | One option per part, composed through anchors; `print`, `random`, `export` |
| ✅ | Interactive builder with welcome, too-small and compact modes |
| ⬜ | Five options per part, option strip, all-options grid |
| ⬜ | Harmonious Randomize with locks and glaze matching |
| ⬜ | The full launch set: 16 pots, 15 soils, 17 trunks, 13 branch styles, 18 tops |
| ⬜ | Finish screen with generated names, `.ans` export, copy to clipboard |
| ⬜ | ASCII mode, mouse support, release builds and packages |

## Development

```sh
go test ./...        # unit tests, golden renders and the 1,000-tree art lint
go vet ./...
```

To review art, write a contact sheet of random trees (add `BITSAI_SHEET_COMPACT=1` for the compact canvas):

```sh
BITSAI_SHEET=sheet.png go test ./internal/compose -run Sheet
```

<details>
<summary>Project layout</summary>

```text
cmd/bitsai/          command-line entry point
art/                 hand-drawn templates, embedded in the binary
internal/
  canvas/            pixel canvas, draw primitives, cleanup passes
  palette/           color ramps, hue-shift ramp builder, xterm-256 mapping
  parts/             anchors shared by the part generators
    pot/ soil/ trunk/ branches/ top/
  compose/           runs the pipeline, fit rules, art lint
  render/            half-block ANSI output
  sharecode/         share code encoding
  export/            PNG export
  tui/               interactive builder
```

</details>

## Acknowledgements

- [cbonsai](https://gitlab.com/jallbrit/cbonsai), the classic terminal bonsai, for the idea of growing trees in a shell.
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss) by Charm, which power the builder.
- [Bonsai Empire](https://www.bonsaiempire.com/origin/bonsai-styles) for its guide to bonsai styles.

## License

[MIT](LICENSE)
