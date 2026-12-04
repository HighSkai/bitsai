<div align="center">

# bitsai

**Build pixel-art bonsai in your terminal.**

Pick a pot, soil, bonsai style, branches and tree type, and a 16-bit bonsai redraws on every keypress.

[![Go Reference](https://pkg.go.dev/badge/github.com/HighSkai/bitsai.svg)](https://pkg.go.dev/github.com/HighSkai/bitsai)
[![Go 1.26+](https://img.shields.io/badge/go-1.26%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/dl/)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
![Status: early development](https://img.shields.io/badge/status-early%20development-orange)

<img src="docs/hero.png" alt="Six bonsai: a crimson Japanese maple, a juniper cascade spilling from a tall pot, a pink cherry blossom, a birch forest planting, a weeping willow and a juniper with a spiral of bare deadwood" width="100%">

**[Gallery](#gallery)** · **[Bonsai styles](#bonsai-styles)** · **[Installation](#installation)** · **[Usage](#usage)** · **[How it works](#how-it-works)** · **[Roadmap](#roadmap)**

</div>

---

## Highlights

- **26 tree types, 14 bonsai styles, 11 pots, 14 soils, 74 colors.** Pines and junipers, autumn maples and ginkgo, cherry blossom, weeping willow, wisteria, azalea, fruiting crabapple and persimmon, snow pine and more, grown as uprights, cascades, clumps, forests, rafts or over a rock.
- **Pixels, not letters.** Every terminal cell draws two square pixels with the `▀` half-block in full color, so trees read like pixel art rather than `#` and `&` characters.
- **Bonsai a grower would recognize.** Styles follow real bonsai practice: an informal upright curves in an S with a branch on the outside of each bend, a slanting tree's first branch grows opposite its lean, a cascade spills over the rim and falls beside the pot, a forest puts its tallest tree at the planting point, branches step shorter going up, and the pot is about two thirds as long as the tree is tall.
- **Parts always fit.** Each part hands measured anchor points to the next, so any of the millions of combinations composes without floating or clipping.
- **Reproducible.** Every tree has a share code like `BTS-203HC-02W00-9T008-H01ST` that rebuilds it exactly.

## Gallery

### Tree types

The top row of the builder picks the tree type; `Tab` cycles its colors. Weeping types look best with Weeping branches.

<table>
<tr>
<td align="center" valign="top" width="25%"><img src="docs/types/cloud-pads.png" width="180" alt="Cloud Pads"><br><b>Cloud Pads</b><br><sub>pine green · dark pine · blue-green</sub></td>
<td align="center" valign="top" width="25%"><img src="docs/types/juniper.png" width="180" alt="Juniper"><br><b>Juniper</b><br><sub>blue-green · sage · emerald</sub></td>
<td align="center" valign="top" width="25%"><img src="docs/types/ficus.png" width="180" alt="Ficus"><br><b>Ficus</b><br><sub>glossy green · variegated</sub></td>
<td align="center" valign="top" width="25%"><img src="docs/types/chinese-elm.png" width="180" alt="Chinese Elm"><br><b>Chinese Elm</b><br><sub>fresh green · olive green</sub></td>
</tr>
<tr>
<td align="center" valign="top"><img src="docs/types/olive.png" width="180" alt="Olive"><br><b>Olive</b><br><sub>silver-green · sage</sub></td>
<td align="center" valign="top"><img src="docs/types/fukien-tea.png" width="180" alt="Fukien Tea"><br><b>Fukien Tea</b><br><sub>dark leaf · glossy green</sub></td>
<td align="center" valign="top"><img src="docs/types/japanese-maple.png" width="180" alt="Japanese Maple"><br><b>Japanese Maple</b><br><sub>crimson · sunset orange · burgundy · spring green</sub></td>
<td align="center" valign="top"><img src="docs/types/trident-maple.png" width="180" alt="Trident Maple"><br><b>Trident Maple</b><br><sub>autumn mix · fire · summer green</sub></td>
</tr>
<tr>
<td align="center" valign="top"><img src="docs/types/ginkgo.png" width="180" alt="Ginkgo"><br><b>Ginkgo</b><br><sub>gold · summer green</sub></td>
<td align="center" valign="top"><img src="docs/types/beech.png" width="180" alt="Beech"><br><b>Beech</b><br><sub>copper · gold · fresh green</sub></td>
<td align="center" valign="top"><img src="docs/types/larch.png" width="180" alt="Larch"><br><b>Larch</b><br><sub>gold · spring green · rust</sub></td>
<td align="center" valign="top"><img src="docs/types/cherry-blossom.png" width="180" alt="Cherry Blossom"><br><b>Cherry Blossom</b><br><sub>pale pink · deep pink · white</sub></td>
</tr>
<tr>
<td align="center" valign="top"><img src="docs/types/weeping-cherry.png" width="180" alt="Weeping Cherry"><br><b>Weeping Cherry</b><br><sub>pale pink · deep pink · white</sub></td>
<td align="center" valign="top"><img src="docs/types/weeping-willow.png" width="180" alt="Weeping Willow"><br><b>Weeping Willow</b><br><sub>willow green · golden willow · spring green</sub></td>
<td align="center" valign="top"><img src="docs/types/wisteria.png" width="180" alt="Wisteria"><br><b>Wisteria</b><br><sub>lilac · violet · white</sub></td>
<td align="center" valign="top"><img src="docs/types/azalea.png" width="180" alt="Azalea"><br><b>Azalea</b><br><sub>magenta · coral · red · white</sub></td>
</tr>
<tr>
<td align="center" valign="top"><img src="docs/types/bougainvillea.png" width="180" alt="Bougainvillea"><br><b>Bougainvillea</b><br><sub>hot pink · purple · orange</sub></td>
<td align="center" valign="top"><img src="docs/types/ume-plum.png" width="180" alt="Ume Plum"><br><b>Ume Plum</b><br><sub>pink · white · red</sub></td>
<td align="center" valign="top"><img src="docs/types/jacaranda.png" width="180" alt="Jacaranda"><br><b>Jacaranda</b><br><sub>violet-blue · lilac</sub></td>
<td align="center" valign="top"><img src="docs/types/crape-myrtle.png" width="180" alt="Crape Myrtle"><br><b>Crape Myrtle</b><br><sub>pink · purple · white</sub></td>
</tr>
<tr>
<td align="center" valign="top"><img src="docs/types/crabapple.png" width="180" alt="Crabapple"><br><b>Crabapple</b><br><sub>red · yellow</sub></td>
<td align="center" valign="top"><img src="docs/types/persimmon.png" width="180" alt="Persimmon"><br><b>Persimmon</b><br><sub>persimmon · orange</sub></td>
<td align="center" valign="top"><img src="docs/types/pomegranate.png" width="180" alt="Pomegranate"><br><b>Pomegranate</b><br><sub>red · coral</sub></td>
<td align="center" valign="top"><img src="docs/types/pyracantha.png" width="180" alt="Pyracantha"><br><b>Pyracantha</b><br><sub>orange · red · yellow</sub></td>
</tr>
<tr>
<td align="center" valign="top"><img src="docs/types/snow-pine.png" width="180" alt="Snow Pine"><br><b>Snow Pine</b><br><sub>pine green · dark pine</sub></td>
<td align="center" valign="top"><img src="docs/types/winter-bare.png" width="180" alt="Winter Bare"><br><b>Winter Bare</b><br><sub>red buds · green buds</sub></td>
<td></td>
<td></td>
</tr>
</table>

### Bonsai styles

The trunk row picks the style. Each follows a classic bonsai form, with its Japanese name underneath. Cascades look best in the tall cascade pots.

<table>
<tr>
<td align="center" valign="top" width="25%"><img src="docs/styles/informal-upright.png" width="180" alt="Informal Upright bonsai"><br><b>Informal Upright</b><br><sub><i>Moyogi</i> · S-curve, apex over the base</sub></td>
<td align="center" valign="top" width="25%"><img src="docs/styles/formal-upright.png" width="180" alt="Formal Upright bonsai"><br><b>Formal Upright</b><br><sub><i>Chokkan</i> · straight, strong taper</sub></td>
<td align="center" valign="top" width="25%"><img src="docs/styles/slanting.png" width="180" alt="Slanting bonsai"><br><b>Slanting</b><br><sub><i>Shakan</i> · leans toward the open side</sub></td>
<td align="center" valign="top" width="25%"><img src="docs/styles/literati.png" width="180" alt="Literati bonsai"><br><b>Literati</b><br><sub><i>Bunjingi</i> · tall, thin, bare until the top</sub></td>
</tr>
<tr>
<td align="center" valign="top"><img src="docs/styles/cascade.png" width="180" alt="Cascade bonsai"><br><b>Cascade</b><br><sub><i>Kengai</i> · falls beside the pot toward its foot</sub></td>
<td align="center" valign="top"><img src="docs/styles/semi-cascade.png" width="180" alt="Semi-Cascade bonsai"><br><b>Semi-Cascade</b><br><sub><i>Han-kengai</i> · reaches out just below the rim</sub></td>
<td align="center" valign="top"><img src="docs/styles/broom.png" width="180" alt="Broom bonsai"><br><b>Broom</b><br><sub><i>Hokidachi</i> · a fan of stems, a domed crown</sub></td>
<td align="center" valign="top"><img src="docs/styles/windswept.png" width="180" alt="Windswept bonsai"><br><b>Windswept</b><br><sub><i>Fukinagashi</i> · every branch downwind</sub></td>
</tr>
<tr>
<td align="center" valign="top"><img src="docs/styles/double-trunk.png" width="180" alt="Double Trunk bonsai"><br><b>Double Trunk</b><br><sub><i>Sokan</i> · two stems from one base</sub></td>
<td align="center" valign="top"><img src="docs/styles/multi-trunk.png" width="180" alt="Multi-Trunk bonsai"><br><b>Multi-Trunk</b><br><sub><i>Kabudachi</i> · three or five stems in a clump</sub></td>
<td align="center" valign="top"><img src="docs/styles/forest.png" width="180" alt="Forest planting"><br><b>Forest</b><br><sub><i>Yose-ue</i> · five or seven trees in one pot</sub></td>
<td align="center" valign="top"><img src="docs/styles/raft.png" width="180" alt="Raft bonsai"><br><b>Raft</b><br><sub><i>Ikadabuki</i> · trunks rising from a fallen one</sub></td>
</tr>
<tr>
<td align="center" valign="top"><img src="docs/styles/root-over-rock.png" width="180" alt="Root over Rock bonsai"><br><b>Root over Rock</b><br><sub><i>Sekijoju</i> · roots clasp a stone</sub></td>
<td align="center" valign="top"><img src="docs/styles/shari.png" width="180" alt="Shari bonsai"><br><b>Shari</b><br><sub><i>Sharimiki</i> · bare deadwood, a jin on top</sub></td>
<td></td>
<td></td>
</tr>
<tr>
<td colspan="4" align="center"><img src="docs/parts/barks.png" alt="Seven bark colors on a formal upright trunk"><br><sub>7 barks for every style: pine · juniper · maple grey · elm · cherry · birch · ficus grey</sub></td>
</tr>
</table>

### Branches

The branch row shapes the side branches of every style. Branches reuse the trunk's bark.

<table>
<tr>
<td align="center" valign="top" width="20%"><img src="docs/parts/classic-tiers.png" width="150" alt="Classic Tiers branches"><br><b>Classic Tiers</b><br><sub>dip, then rise</sub></td>
<td align="center" valign="top" width="20%"><img src="docs/parts/horizontal-shelves.png" width="150" alt="Horizontal Shelves branches"><br><b>Horizontal Shelves</b><br><sub>flat and wide</sub></td>
<td align="center" valign="top" width="20%"><img src="docs/parts/upswept.png" width="150" alt="Upswept branches"><br><b>Upswept</b><br><sub>steep, flame-like</sub></td>
<td align="center" valign="top" width="20%"><img src="docs/parts/weeping.png" width="150" alt="Weeping branches"><br><b>Weeping</b><br><sub>arch up, then droop</sub></td>
<td align="center" valign="top" width="20%"><img src="docs/parts/sparse-literati.png" width="150" alt="Sparse Literati branches"><br><b>Sparse Literati</b><br><sub>up to three, near the top</sub></td>
</tr>
</table>

### Pots and soils

Eleven pots: classic shapes, tall cascade pots for trees that spill, and fancy pots with scalloped rims, arched feet, painted bands and gold.

<table>
<tr>
<td align="center" valign="top" width="25%"><img src="docs/parts/classic-rectangle.png" width="180" alt="Classic Rectangle pot"><br><b>Classic Rectangle</b><br><sub>sharp corners, block feet</sub></td>
<td align="center" valign="top" width="25%"><img src="docs/parts/shallow-oval.png" width="180" alt="Shallow Oval pot"><br><b>Shallow Oval</b><br><sub>a low tray</sub></td>
<td align="center" valign="top" width="25%"><img src="docs/parts/round-bowl.png" width="180" alt="Round Bowl pot"><br><b>Round Bowl</b><br><sub>wide mouth, foot ring</sub></td>
<td align="center" valign="top" width="25%"><img src="docs/parts/drum.png" width="180" alt="Drum pot"><br><b>Drum</b><br><sub>straight sides, nail-head studs</sub></td>
</tr>
<tr>
<td align="center" valign="top"><img src="docs/parts/hexagon.png" width="180" alt="Hexagon pot"><br><b>Hexagon</b><br><sub>three faces, ridged edges</sub></td>
<td align="center" valign="top"><img src="docs/parts/square-cascade.png" width="180" alt="Square Cascade pot"><br><b>Square Cascade</b><br><sub>tall and square</sub></td>
<td align="center" valign="top"><img src="docs/parts/round-cascade.png" width="180" alt="Round Cascade pot"><br><b>Round Cascade</b><br><sub>a tall cylinder</sub></td>
<td align="center" valign="top"><img src="docs/parts/lotus.png" width="180" alt="Lotus pot"><br><b>Lotus</b><br><sub>scalloped petal rim</sub></td>
</tr>
<tr>
<td align="center" valign="top"><img src="docs/parts/cloud-foot.png" width="180" alt="Cloud-Foot pot"><br><b>Cloud-Foot</b><br><sub>an oval on arched feet</sub></td>
<td align="center" valign="top"><img src="docs/parts/painted-porcelain.png" width="180" alt="Painted Porcelain pot"><br><b>Painted Porcelain</b><br><sub>cobalt zigzag band</sub></td>
<td align="center" valign="top"><img src="docs/parts/gilded-rectangle.png" width="180" alt="Gilded Rectangle pot"><br><b>Gilded Rectangle</b><br><sub>gold lip, band and feet</sub></td>
<td></td>
</tr>
<tr>
<td colspan="4" align="center"><img src="docs/parts/glazes.png" alt="The Classic Rectangle in all twelve glazes"><br><sub>12 glazes for every plain pot: celadon · unglazed brown · cobalt · red clay · purple clay · namako · oxblood · matte black · crackle white · ochre · moss glaze · slate<br>Painted Porcelain comes in porcelain, celadon and crackle white; Gilded Rectangle in matte black, oxblood, cobalt, namako and celadon</sub></td>
</tr>
</table>

Fourteen top dressings: bonsai grits and gravels, and moss on its own or scattered with fallen leaves, petals or tiny flowers. Moss soils come in light and deep green.

<table>
<tr>
<td align="center" valign="top" width="20%"><img src="docs/parts/akadama.png" width="150" alt="Akadama soil"><br><b>Akadama</b><br><sub>red-brown clay grit</sub></td>
<td align="center" valign="top" width="20%"><img src="docs/parts/mountain-moss.png" width="150" alt="Mountain Moss soil"><br><b>Mountain Moss</b><br><sub>a lit cushion of moss</sub></td>
<td align="center" valign="top" width="20%"><img src="docs/parts/lava-rock.png" width="150" alt="Lava Rock soil"><br><b>Lava Rock</b><br><sub>dark volcanic grit</sub></td>
<td align="center" valign="top" width="20%"><img src="docs/parts/pumice-mix.png" width="150" alt="Pumice Mix soil"><br><b>Pumice Mix</b><br><sub>akadama with pale pumice</sub></td>
<td align="center" valign="top" width="20%"><img src="docs/parts/snow.png" width="150" alt="Snow soil"><br><b>Snow</b><br><sub>a deep, bright drift</sub></td>
</tr>
<tr>
<td align="center" valign="top"><img src="docs/parts/kanuma.png" width="150" alt="Kanuma soil"><br><b>Kanuma</b><br><sub>yellow grit for azaleas, or brown kiryu</sub></td>
<td align="center" valign="top"><img src="docs/parts/river-gravel.png" width="150" alt="River Gravel soil"><br><b>River Gravel</b><br><sub>mixed grey and pale stones</sub></td>
<td align="center" valign="top"><img src="docs/parts/raked-gravel.png" width="150" alt="Raked Gravel soil"><br><b>Raked Gravel</b><br><sub>white, sand or grey, with grooves</sub></td>
<td align="center" valign="top"><img src="docs/parts/sand.png" width="150" alt="Sand soil"><br><b>Sand</b><br><sub>low and fine</sub></td>
<td align="center" valign="top"><img src="docs/parts/bark-mulch.png" width="150" alt="Bark Mulch soil"><br><b>Bark Mulch</b><br><sub>red-brown pine bark chips</sub></td>
</tr>
<tr>
<td align="center" valign="top"><img src="docs/parts/potting-mix.png" width="150" alt="Potting Mix soil"><br><b>Potting Mix</b><br><sub>dark compost with perlite</sub></td>
<td align="center" valign="top"><img src="docs/parts/fallen-leaves.png" width="150" alt="Fallen Leaves soil"><br><b>Fallen Leaves</b><br><sub>red, gold and orange on moss</sub></td>
<td align="center" valign="top"><img src="docs/parts/fallen-petals.png" width="150" alt="Fallen Petals soil"><br><b>Fallen Petals</b><br><sub>pink and white on moss</sub></td>
<td align="center" valign="top"><img src="docs/parts/flowering-moss.png" width="150" alt="Flowering Moss soil"><br><b>Flowering Moss</b><br><sub>tiny white and yellow flowers</sub></td>
<td></td>
</tr>
</table>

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

The live preview sits on the left. The five part rows sit on the right, each level with its part: the pot row beside the pot, the soil row beside the soil, up to the top row beside the crown. You build bottom up, from the pot. Each row shows its option, its position (`3/26`), a swatch of its colors and its variation seed.

| Key | Action |
| --- | --- |
| `←` `→` or `h` `l` | Previous / next option in the focused row |
| `↑` `↓` or `k` `j` | Move up toward the top, or down toward the pot |
| `Enter` | Confirm the row and move up to the next part |
| `Esc` | Go back down one row; on the pot, ask before quitting |
| `r` | Re-roll a fresh variation of the same option |
| `Tab` / `Shift+Tab` | Next / previous color |
| `q` or `Ctrl+C` | Quit |

The full-size preview needs a window of about 113 × 35. Smaller windows, down to about 89 × 27, get the compact preview instead.

### Share codes

A share code packs the option, color and variation seed of all five rows into 20 characters. Codes ignore case and dashes, and read `I`/`L` as `1` and `O` as `0`, so they survive being typed by hand.

```sh
bitsai print --seed BTS-203HC-02W00-9T008-H01ST
```

<p align="center"><img src="docs/trees.png" alt="Twenty-four trees from bitsai random on dark and light backgrounds" width="100%"><br><sub>Twenty-four trees from <code>bitsai random</code>. Empty pixels are transparent, so your terminal's own background shows through.</sub></p>

## How it works

Every tree is built bottom up by five generators. Each draws its own layer of pixels and hands measured anchor points to the next, so any combination fits. The same tree, one part at a time:

<table>
<tr>
<td width="38%"><img src="docs/how/1-pot.png" alt="Step 1: an empty shallow oval pot"></td>
<td>

**1 · Pot.** The pot is drawn first and sets the size budget for everything above it. Each pot is a hand-drawn template of ramp slots in [`art/`](art): its middle column repeats to stretch the pot to a seeded length, and rows marked `*` repeat to make cascade pots tall or drop away on the compact canvas. The glaze turns slots into colors (fancy pots add a second material for gold bands and painted patterns), a seed sprinkles glaze speckle, and a 1 px cast shadow sits under the foot.

*Hands on:* the rim height, the opening, and the planting point: one third of the way along for rectangles and ovals, the center for round, hexagonal and cascade pots.

</td>
</tr>
<tr>
<td>

**2 · Soil.** The soil fills the opening with a band two pixels deep that mounds up toward the planting point: low for grit, a cushion for moss, a drift for snow. The surface row is shaded at the back edge for grit and lit for moss and snow. Granules sit on a jittered 3 px grid so they never clump, each 2 px wide and drawn from one material or a mix: grey and pale stones for river gravel, red and gold for fallen leaves, pink and white for petals. Raked gravel has grooves along its surface instead.

*Hands on:* the surface height of every column, and the trunk base.

</td>
<td width="38%"><img src="docs/how/2-soil.png" alt="Step 2: moss mounded in the pot"></td>
</tr>
<tr>
<td><img src="docs/how/3-trunk.png" alt="Step 3: an S-curved trunk rising from the moss"><br><br><img src="docs/how/3-trunk-styles.png" alt="Bare trunks of a cascade, a multi-trunk clump, a forest planting and a tree on a rock"></td>
<td>

**3 · Trunk.** The trunk sets the tree's height budget, 1.5× the pot's length (or its height, for cascade pots), and a base as thick as the pot is deep (capped for tall cascade pots). Most styles are one tapered curve through 7–10 control points, smoothed with a Catmull-Rom spline, with a root flare and two surface roots that hug the soil: alternating bends for informal upright, almost none for formal upright, a steady lean for slanting and windswept, many small crooks on a thin trunk for literati. The rest build on the same curve:

- **Cascades** lean to the nearer rim, spill over it and zig-zag down beside the pot, with a short head rising from the bend. Their size comes from the room between the pot and the canvas edge.
- **Broom** forks a third of the way up into a fan of stems. **Double** and **multi-trunk** grow two, three or five stems from one base, each smaller and leaning further out.
- **Forest** plants five or seven trees across the pot, tallest at the planting point. **Raft** raises them from a trunk lying along the soil.
- **Root over rock** draws a shaded, cracked stone and perches the tree on it, with roots along its outline and down its face.
- **Shari** bares a band of deadwood that spirals up the trunk and ends in a jin above the crown.

Every pixel is shaded by which way the wood faces the top-left light, seeded dashes add bark texture, and anything inside the pot below the soil line is erased.

*Hands on:* a branch socket on the outside of every bend (all downwind for windswept, outward for cascades and the outer stems of a clump), a back socket between bends, a crown point on top of every stem, and how far beside the pot a cascade may hang.

</td>
</tr>
<tr>
<td>

**4 · Branches.** Each socket grows a branch of length *L* whose height along it follows *L*·(dip − arch)·sin(π*u*) − *L*·lift·*u*². Different settings give the styles: classic tiers dip then rise, shelves stay flat, upswept climb, and weeping arch up then droop. Branches get shorter going up and scale with their stem. Back sockets grow short branches behind the trunk, and their pads are drawn one ramp step darker, for depth without perspective. Drooping pads stay three pixels clear of the soil, except beside the pot, where a cascade's pads may hang down to its foot.

*Hands on:* a pad tip for each branch and one for every stem's crown, which mark where the foliage sits and where twigs attach.

</td>
<td><img src="docs/how/4-branches.png" alt="Step 4: thin branches reaching out from the trunk"></td>
</tr>
<tr>
<td><img src="docs/how/5-top.png" alt="Step 5: pink cherry blossom pads on every branch"></td>
<td>

**5 · Top.** The tree type draws at every tip: back pads first, then bottom up, so higher pads overlap lower ones. A pad is three rows of overlapping leaf clumps. Each clump is lit from the top-left, and the pad darkens toward a flat underside, outlined on the bottom and right only.

Accents are stamped inside the pad, never past its edge, so nothing floats: 2 px blossoms and berries, 5 px flower clusters, 2×2 fruit, snow along the top. Weeping types hang strands from each pad's underside. Bare types fan out forked twigs with buds or blossoms beside them.

</td>
</tr>
<tr>
<td>

**Rendering.** Each terminal cell is one column wide and two pixels tall (the black lines here). `▀` takes the top pixel as its text color and the bottom pixel as its background, and since cells are about twice as tall as wide, pixels come out square. Empty pixels print as nothing, so your own background shows through. Colors are 24-bit where the terminal supports it, and the nearest xterm-256 color otherwise.

</td>
<td><img src="docs/how/half-block.png" alt="A close-up of a cherry pad's edge with lines between terminal cells, each one pixel wide and two pixels tall"></td>
</tr>
<tr>
<td><img src="docs/how/ramps.png" alt="Ten color ramps, each from outline to highlight"></td>
<td>

**Color and light.** Every material has a ramp of six steps: outline, deep, shade, base, light, highlight. Most ramps are built from one base color by hue shifting the way pixel artists do by hand: lights drift toward yellow, darks toward blue-purple. A test checks that all 74 ramps step evenly from dark to light.

*Shown, top to bottom:* pine foliage, cherry blossom, crimson, gold, willow green, pine bark, birch, celadon, cobalt and akadama.

</td>
</tr>
</table>

### Fitting and cleanup

- **Depth.** Every pixel carries a depth, so the layers stack correctly: back branches and back pads, then side branches, the trunk, and front pads.
- **Never clipped.** If any part would leave the canvas, the whole tree is regrown with a smaller height budget, up to three tries. Cascades also pull in closer to the pot.
- **Cleanup.** Thin lines lose the corner pixel of L-shaped steps, outlines go on the shaded sides only, and any pixel that shares no material with its neighbors is removed or absorbed. This pass is a big part of what makes the trees look drawn rather than generated.
- **Art lint.** The test suite composes 1,000 random trees at each canvas size and checks that nothing leaves the canvas, every trunk stands on the soil or its stone, every pixel of the tree connects back to a trunk, and nothing covers the pot rim.

### How each tree type is made

Every tree type is one line of settings for the same top generator: a shape, leaf colors and an accent. `Tab` cycles the colors in the last column.

| Tree type | Shape | Leaves and accents | Colors |
| --- | --- | --- | --- |
| Cloud Pads | pads | pine-style cloud pads | pine green, dark pine, blue-green |
| Juniper | round pads | fuller, rounder puffs | blue-green, sage, emerald |
| Ficus | round pads | variegated mixes cream leaves into the green | glossy green, variegated |
| Chinese Elm | airy pads | small, loose clumps | fresh green, olive green |
| Olive | airy pads | bright leaf flecks | silver-green, sage |
| Fukien Tea | pads | tiny white 2 px flowers | dark leaf, glossy green |
| Japanese Maple | pads | bright leaf flecks | crimson, sunset orange, burgundy, spring green |
| Trident Maple | pads | clumps mix the color's ramps | autumn mix (crimson, orange, gold), fire (crimson, orange), summer green |
| Ginkgo | airy pads | small, loose clumps | gold, summer green |
| Beech | pads | full pads | copper, gold, fresh green |
| Larch | airy pads | small, loose clumps | gold, spring green, rust |
| Cherry Blossom | pads | near-white flecks | pale pink, deep pink, white |
| Weeping Cherry | weeping | strands of blossom, near-white flecks | pale pink, deep pink, white |
| Weeping Willow | weeping | the longest strands | willow green, golden willow, spring green |
| Wisteria | weeping | green pads, short strands of flowers | lilac, violet, white |
| Azalea | pads | dark leaves, 5 px flower clusters | magenta, coral, red, white |
| Bougainvillea | pads | dense flower clusters | hot pink, purple, orange |
| Ume Plum | bare | forked twigs with 2×2 blossoms | pink, white, red |
| Jacaranda | airy pads | fern leaves, flower clusters | violet-blue, lilac |
| Crape Myrtle | pads | flower clusters | pink, purple, white |
| Crabapple | pads | 2×2 fruit | red, yellow |
| Persimmon | airy pads | 2×2 fruit on few leaves | persimmon, orange |
| Pomegranate | pads | glossy leaves, 2×2 fruit | red, coral |
| Pyracantha | pads | dark leaves, 2 px berries | orange, red, yellow |
| Snow Pine | pads | snow along the top of every pad | pine green, dark pine |
| Winter Bare | bare | forked twigs with 1×2 buds | red buds, green buds |

Colors follow the species, from flowering-bonsai guides and growers' notes on autumn color. For example, trident maple can turn red, orange or yellow, ginkgo turns gold, and beech turns copper.

## Roadmap

bitsai is in early development. The engine is complete end to end; most of the remaining work is art.

| Status | Milestone |
| :---: | --- |
| ✅ | Pixel canvas, half-block renderer, 256-color fallback |
| ✅ | Color ramps, stretchable hand-drawn templates |
| ✅ | Parts composed through anchors; `print`, `random`, `export` |
| ✅ | Interactive builder with welcome, too-small and compact modes |
| ✅ | 26 tree types, 14 bonsai styles, 5 branch styles, 14 soils, 11 pots, 74 colors |
| ⬜ | Option strip and an all-options grid in the builder |
| ⬜ | Harmonious Randomize with locks and glaze matching |
| ⬜ | More pots: crescent, rock slab and training box |
| ⬜ | Finish screen with generated names, `.ans` export, copy to clipboard |
| ⬜ | ASCII mode, mouse support, release builds and packages |

## Development

```sh
go test ./...        # unit tests, golden renders and the 1,000-tree art lint
go vet ./...
```

Every image in this README is drawn by the real generators. To redraw them after changing the art:

```sh
BITSAI_DOCS=$PWD/docs go test ./internal/compose -run Docs               # galleries and how-it-works images
BITSAI_SHEET=$PWD/docs/trees.png go test ./internal/compose -run Sheet  # the random contact sheet
```

<details>
<summary>Project layout</summary>

```text
cmd/bitsai/          command-line entry point
art/                 hand-drawn pot templates, embedded in the binary
internal/
  canvas/            pixel canvas, draw primitives, cleanup passes
  palette/           color ramps, hue-shift ramp builder, xterm-256 mapping
  parts/             anchors shared by the part generators
    pot/ soil/ trunk/ branches/ top/
  compose/           runs the pipeline, fit rules, art lint, README images
  render/            half-block ANSI output
  sharecode/         share code encoding
  export/            PNG export
  tui/               interactive builder
```

</details>

## Acknowledgements

- [cbonsai](https://gitlab.com/jallbrit/cbonsai), the classic terminal bonsai, for the idea of growing trees in a shell.
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss) by Charm, which power the builder.
- [Bonsai Empire](https://www.bonsaiempire.com/origin/bonsai-styles) for its guide to bonsai styles, and [bonsai4me](https://bonsai4me.com/autumn-fall-colours-in-bonsai/) for its notes on autumn color.

## License

[MIT](LICENSE)
