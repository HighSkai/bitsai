// Package tui is the interactive builder: the live preview on the left, the
// five part rows on the right, a key hint bar at the bottom.
package tui

import (
	"fmt"
	"image"
	"math"
	"math/rand/v2"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/HighSkai/bitsai/internal/compose"
	"github.com/HighSkai/bitsai/internal/palette"
	"github.com/HighSkai/bitsai/internal/parts"
	"github.com/HighSkai/bitsai/internal/render"
)

type Row struct {
	parts.Pick
	Confirmed bool
}

type Model struct {
	Rows         [5]Row
	Focus        int
	version      string
	mode         render.Mode
	building     bool // false while the welcome box is up
	askQuit      bool // Esc on the first row asks before quitting
	forceCompact bool
	w, h         int
	size         image.Point // preview canvas in pixels
	drawn        parts.Tree
	preview      string
	lines        [5]int // the preview line each part's row sits on
	optionWidth  int
}

// New opens on the welcome box, or straight in the builder when a tree is
// given. The preview switches to the compact canvas when the window is too
// small for the default one, or always with compact.
func New(version string, mode render.Mode, t *parts.Tree, compact bool) Model {
	m := Model{version: version, mode: mode, forceCompact: compact, size: compose.Default}
	if compact {
		m.size = compose.Compact
	}
	if t != nil {
		m.building = true
		for i := range t {
			m.Rows[i].Pick = t[i]
		}
	}
	for _, cat := range compose.Categories {
		for _, o := range cat.Options {
			m.optionWidth = max(m.optionWidth, len(o.Name))
		}
	}
	m.draw()
	return m
}

func (m Model) Tree() parts.Tree {
	var t parts.Tree
	for i, r := range m.Rows {
		t[i] = r.Pick
	}
	return t
}

// draw recomposes the preview; a full compose takes a few milliseconds, so
// every keypress can afford one.
func (m *Model) draw() {
	m.drawn = m.Tree()
	c, a := compose.Compose(m.drawn, m.size.X, m.size.Y)
	m.preview = lipgloss.PlaceHorizontal(m.size.X, lipgloss.Left, strings.TrimSuffix(render.ANSI(c, m.mode), "\n"))
	m.lines = rowLines(a, (m.size.Y+1)/2)
}

// rowLines puts each part's row level with that part in the preview (a
// terminal line holds two pixel rows), so the rows read bottom up like the
// tree: pot, soil, trunk, branches, top. Rows are two lines tall and kept a
// line apart, nudged as little as needed to fit.
func rowLines(a *parts.Anchors, height int) [5]int {
	n := len(a.Tips) - len(a.Crowns) // the branches add the crown pads last
	apex := a.Tips[n]
	for _, t := range a.Tips[n:] {
		if t.Y < apex.Y {
			apex = t
		}
	}
	lowest := apex.Y // the lowest branch socket, where the bare trunk ends
	for _, s := range a.Sockets {
		lowest = math.Max(lowest, s.Y)
	}
	branches := (lowest + apex.Y) / 2
	if side := a.Tips[:n]; len(side) > 0 {
		branches = 0
		for _, t := range side {
			branches += t.Y / float64(len(side))
		}
	}
	y := [5]float64{
		float64(a.RimY) + float64(a.PotH)/2,
		float64(a.Base.Y+a.RimY) / 2,
		(float64(a.Base.Y) + lowest) / 2,
		branches,
		apex.Y,
	}
	var l [5]int
	for i := range l {
		l[i] = int(y[i]) / 2
	}
	l[4] = max(l[4], 0)
	for i := 3; i >= 0; i-- { // top down: no row starts inside the one above
		l[i] = max(l[i], l[i+1]+3)
	}
	l[0] = min(l[0], height-2)
	for i := 1; i < 5; i++ { // bottom up: and none runs off the bottom
		l[i] = min(l[i], l[i-1]-3)
	}
	return l
}

// fits reports whether the builder fits the window with a preview canvas of
// size p. Everything around the preview has a fixed size, so measure it once
// from the current layout.
func (m Model) fits(p image.Point) bool {
	b := m.builder()
	chromeW := lipgloss.Width(b) - lipgloss.Width(m.preview)
	chromeH := lipgloss.Height(b) - lipgloss.Height(m.preview)
	return m.w >= p.X+chromeW && m.h >= (p.Y+1)/2+chromeH
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		size := compose.Default
		if m.forceCompact || !m.fits(size) {
			size = compose.Compact
		}
		if size != m.size {
			m.size = size
			m.draw()
		}
	case tea.KeyPressMsg:
		cmd := m.key(msg.String())
		if m.Tree() != m.drawn {
			m.draw()
		}
		return m, cmd
	}
	return m, nil
}

func (m *Model) key(k string) tea.Cmd {
	if k == "ctrl+c" {
		return tea.Quit
	}
	if !m.building {
		switch k {
		case "enter":
			m.building = true
		case "r":
			m.building = true
			t := compose.Random(rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())))
			for i := range t {
				m.Rows[i].Pick = t[i]
			}
		case "q", "esc":
			return tea.Quit
		}
		return nil
	}
	if m.askQuit {
		m.askQuit = false
		if k == "y" || k == "q" || k == "enter" {
			return tea.Quit
		}
		return nil
	}

	row := &m.Rows[m.Focus]
	opts := compose.Categories[m.Focus].Options
	colors := max(1, len(opts[row.Option].Colors))
	switch k {
	case "q":
		return tea.Quit
	case "left", "h", "right", "l":
		step := 1
		if k == "left" || k == "h" {
			step = len(opts) - 1
		}
		row.Option = (row.Option + step) % len(opts)
		if row.Color >= max(1, len(opts[row.Option].Colors)) {
			row.Color = 0
		}
	case "up", "k": // rows run bottom up, pot at the bottom, so up means toward the top
		m.Focus = min(len(m.Rows)-1, m.Focus+1)
	case "down", "j":
		m.Focus = max(0, m.Focus-1)
	case "enter":
		row.Confirmed = true
		m.Focus = min(len(m.Rows)-1, m.Focus+1) // the finish screen arrives in phase 8
	case "esc":
		if m.Focus == 0 {
			m.askQuit = true
		} else {
			m.Focus--
			m.Rows[m.Focus].Confirmed = false
		}
	case "r":
		row.Seed = (row.Seed + 1 + rand.IntN(compose.MaxSeed)) % (compose.MaxSeed + 1) // never the same seed twice in a row
	case "tab":
		row.Color = (row.Color + 1) % colors
	case "shift+tab":
		row.Color = (row.Color + colors - 1) % colors
	}
	return nil
}

var (
	faint = lipgloss.NewStyle().Faint(true)
	bold  = lipgloss.NewStyle().Bold(true)
	frame = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
)

func (m Model) View() tea.View {
	var s string
	if !m.building {
		s = m.welcome()
	} else {
		s = m.builder()
		if w, h := lipgloss.Width(s), lipgloss.Height(s); m.w > 0 && (w > m.w || h > m.h) {
			s = fmt.Sprintf("bitsai needs a %d × %d window\nthis one is %d × %d\n\nmake it bigger, or press q to quit", w, h, m.w, m.h)
		}
	}
	v := tea.NewView(lipgloss.Place(m.w, m.h, lipgloss.Center, lipgloss.Center, s))
	v.AltScreen = true
	v.WindowTitle = "bitsai"
	return v
}

func (m Model) welcome() string {
	body := strings.Join([]string{
		bold.Render("bitsai") + " " + faint.Render(m.version),
		"pixel-art bonsai for your terminal",
		"",
		"←/→  change the part in a row",
		"enter  confirm it and move up to the next part",
		"r  re-roll a fresh variation",
		"",
		faint.Render("enter start   r random tree   q quit"),
	}, "\n")
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 3).Render(body)
}

func (m Model) builder() string {
	h := lipgloss.Height(m.preview)
	lines := make([]string, h)
	for i, r := range m.Rows {
		for j, s := range strings.Split(m.row(i, r), "\n") {
			if at := m.lines[i] + j; at >= 0 && at < h {
				lines[at] = s
			}
		}
	}
	panel := lipgloss.NewStyle().Padding(0, 2).Render(strings.Join(lines, "\n"))
	divider := frame.Render(strings.TrimSuffix(strings.Repeat("│\n", h), "\n"))
	body := lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.NewStyle().Padding(0, 1).Render(m.preview),
		divider,
		panel)
	// Lip Gloss borders have no title, so the top edge is drawn by hand
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder(), false, true, true, true).
		BorderForeground(lipgloss.Color("8")).Render(body)
	w := lipgloss.Width(box)
	title := frame.Render("╭─ ") + bold.Render("bitsai") + frame.Render(" "+strings.Repeat("─", max(0, w-11))+"╮")

	hints := " ←/→ option   ↑/↓ row   enter confirm   esc back   r re-roll   tab color   q quit"
	if m.askQuit {
		hints = " quit bitsai? y/n"
	}
	return lipgloss.JoinVertical(lipgloss.Left, title, box, faint.Render(hints))
}

// row renders one part row:
//
//	▸ TRUNK     <  Informal Upright  >  1/1
//	  ✓         ██ pine bark   seed 19C
func (m Model) row(i int, r Row) string {
	cat := compose.Categories[i]
	opt := cat.Options[r.Option]
	focused := i == m.Focus

	marker, check := " ", " "
	if focused {
		marker = "▸"
	}
	if r.Confirmed {
		check = "✓"
	}
	name := opt.Name
	pad := m.optionWidth - len(name)
	name = strings.Repeat(" ", pad/2) + name + strings.Repeat(" ", pad-pad/2)
	label := fmt.Sprintf("%-9s", strings.ToUpper(cat.Name))
	line1 := fmt.Sprintf("%s %s <  %s  >  %d/%d", marker, label, name, r.Option+1, len(cat.Options))

	// branches have no colors of their own; they wear the trunk's bark
	colorName, mats := "same as trunk", []uint8(nil)
	if len(opt.Colors) > 0 {
		colorName, mats = parts.Variant(opt.Colors[r.Color])
	} else if t := compose.Categories[2].Options[m.Rows[2].Option]; len(t.Colors) > 0 {
		_, mats = parts.Variant(t.Colors[m.Rows[2].Color])
	}
	// three cells, so a mixed variant like "autumn mix" shows each of its colors
	swatch := "   "
	if len(mats) > 0 && m.mode != render.NoColor {
		swatch = ""
		for i := range 3 {
			swatch += lipgloss.NewStyle().Foreground(palette.Mat(mats[i%len(mats)])[palette.Base]).Render("█")
		}
	}
	text := faint
	if focused {
		text = lipgloss.NewStyle()
		line1 = bold.Render(line1)
	} else {
		line1 = faint.Render(line1)
	}
	// styled separately so the swatch's reset doesn't cut the text style short
	return line1 + "\n" + text.Render(check+" "+strings.Repeat(" ", len(label))+" ") + swatch +
		text.Render(fmt.Sprintf(" %-16s seed %03X", colorName, r.Seed))
}
