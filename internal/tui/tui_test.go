package tui

import (
	"image"
	"math/rand/v2"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/HighSkai/bitsai/internal/compose"
	"github.com/HighSkai/bitsai/internal/render"
)

func press(t *testing.T, m Model, keys ...tea.KeyPressMsg) (Model, tea.Cmd) {
	t.Helper()
	var cmd tea.Cmd
	for _, k := range keys {
		var next tea.Model
		next, cmd = m.Update(k)
		m = next.(Model)
	}
	return m, cmd
}

func key(s string) tea.KeyPressMsg { return tea.KeyPressMsg{Code: rune(s[0]), Text: s} }

var (
	enter    = tea.KeyPressMsg{Code: tea.KeyEnter}
	esc      = tea.KeyPressMsg{Code: tea.KeyEscape}
	tab      = tea.KeyPressMsg{Code: tea.KeyTab}
	shiftTab = tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	left     = tea.KeyPressMsg{Code: tea.KeyLeft}
	right    = tea.KeyPressMsg{Code: tea.KeyRight}
	up       = tea.KeyPressMsg{Code: tea.KeyUp}
)

func quits(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func TestBuildAndChangeATree(t *testing.T) {
	m := New("test", render.TrueColor, nil, false)
	if m.building {
		t.Fatal("should open on the welcome box")
	}
	m, _ = press(t, m, enter)
	if !m.building || m.Focus != 0 {
		t.Fatal("enter should open the builder on the first row")
	}

	// ←/→ cycle the focused row's options and wrap around at both ends
	m, _ = press(t, m, up, up, up, up) // TOP sits at the top of the panel
	tops := len(compose.Categories[4].Options)
	before := m.preview
	m, _ = press(t, m, right)
	if m.Rows[4].Option != 1 || m.preview == before {
		t.Errorf("right should pick the next tree and redraw, got option %d", m.Rows[4].Option)
	}
	m, _ = press(t, m, left, left)
	if m.Rows[4].Option != tops-1 {
		t.Errorf("left from the first tree should wrap to the last (%d), got %d", tops-1, m.Rows[4].Option)
	}
	m, _ = press(t, m, key("l"), key("h"))
	if m.Rows[4].Option != tops-1 {
		t.Errorf("l then h should land back on %d, got %d", tops-1, m.Rows[4].Option)
	}
	m, _ = press(t, m, tab)
	if m.Rows[4].Color != 1 {
		t.Errorf("tab should pick the tree's next color")
	}
	m, _ = press(t, m, right) // the first tree has fewer colors; the color must stay valid
	if c := m.Rows[4].Color; c >= len(compose.Categories[4].Options[0].Colors) {
		t.Errorf("color %d is out of range after changing tree", c)
	}
	m, _ = press(t, m, key("j"), key("j"), key("j"), key("j")) // back down to the pot

	before = m.preview
	m, _ = press(t, m, tab) // next pot glaze
	if m.Rows[0].Color != 1 || m.preview == before {
		t.Errorf("tab should change the glaze and redraw: color %d", m.Rows[0].Color)
	}
	m, _ = press(t, m, shiftTab, shiftTab)
	if last := len(compose.Categories[0].Options[0].Colors) - 1; m.Rows[0].Color != last {
		t.Errorf("shift+tab should wrap backwards to the last glaze (%d), got %d", last, m.Rows[0].Color)
	}

	seed := m.Rows[0].Seed
	m, _ = press(t, m, key("r"))
	if m.Rows[0].Seed == seed {
		t.Error("r should re-roll the seed")
	}

	m, _ = press(t, m, enter, enter)
	if !m.Rows[0].Confirmed || !m.Rows[1].Confirmed || m.Focus != 2 {
		t.Errorf("enter should confirm and move down: focus %d", m.Focus)
	}
	m, _ = press(t, m, esc)
	if m.Focus != 1 || m.Rows[1].Confirmed {
		t.Errorf("esc should go back up and reopen that row: focus %d", m.Focus)
	}

	m, _ = press(t, m, esc)
	m, cmd := press(t, m, esc)
	if !m.askQuit || quits(cmd) {
		t.Fatal("esc on the first row should ask before quitting")
	}
	m, cmd = press(t, m, key("n"))
	if m.askQuit || quits(cmd) {
		t.Fatal("n should cancel quitting")
	}
	_, cmd = press(t, m, key("q"))
	if !quits(cmd) {
		t.Fatal("q should quit")
	}
}

func TestScreens(t *testing.T) {
	m := New("test", render.TrueColor, nil, false)
	m, _ = press(t, m, key("r")) // random tree straight from the welcome box

	for _, tc := range []struct {
		w, h     int
		size     image.Point
		tooSmall bool
	}{
		{200, 60, compose.Default, false},
		{120, 30, compose.Compact, false}, // the Claude terminal panel
		{80, 24, compose.Compact, true},
	} {
		next, _ := m.Update(tea.WindowSizeMsg{Width: tc.w, Height: tc.h})
		got := next.(Model)
		v := got.View().Content
		if got.size != tc.size || strings.Contains(v, "bigger") != tc.tooSmall {
			t.Errorf("%d×%d: canvas %v, too-small %v; want %v, %v", tc.w, tc.h, got.size, !tc.tooSmall, tc.size, tc.tooSmall)
		}
		if trunk := compose.Categories[2].Options[got.Rows[2].Option].Name; !tc.tooSmall && (!strings.Contains(v, "TRUNK") || !strings.Contains(v, trunk)) {
			t.Errorf("%d×%d: builder view is missing its rows:\n%s", tc.w, tc.h, v)
		}
	}

	forced, _ := New("test", render.TrueColor, nil, true).Update(tea.WindowSizeMsg{Width: 200, Height: 60})
	if forced.(Model).size != compose.Compact {
		t.Error("--compact should keep the compact canvas in a big window")
	}
}

// The rows read bottom up like the tree, each level with its part.
func TestRowsLineUpWithTheirParts(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	for _, size := range []image.Point{compose.Default, compose.Compact} {
		h := (size.Y + 1) / 2
		for range 300 {
			tree := compose.Random(r)
			_, a := compose.Compose(tree, size.X, size.Y)
			l := rowLines(a, h)
			if l[4] < 0 || l[0] > h-2 {
				t.Fatalf("%v %+v: rows %v run off a %d-line preview", size, tree, l, h)
			}
			for i := 1; i < 5; i++ {
				if l[i] > l[i-1]-3 {
					t.Fatalf("%v %+v: rows %v are out of order or overlap", size, tree, l)
				}
			}
			// the pot's row starts on one of the pot's own lines
			if top, bottom := a.RimY/2, (a.RimY+a.PotH-1)/2; l[0] < top || l[0] > bottom {
				t.Errorf("%v %+v: pot row on line %d, pot spans lines %d-%d", size, tree, l[0], top, bottom)
			}
		}
	}
}
