package palette

import "testing"

func TestShiftedRampGetsLighterSlotBySlot(t *testing.T) {
	for _, base := range []string{"#8A5A3C", "#2F5DA8", "#7FAE94", "#202020"} {
		r := Shifted(base)
		for s := Outline; s < Highlight; s++ {
			_, _, a := toHSL(r[s])
			_, _, b := toHSL(r[s+1])
			if a >= b {
				t.Errorf("%s: slot %d (%v) is not darker than slot %d (%v)", base, s, r[s], s+1, r[s+1])
			}
		}
	}
}

func TestXterm256(t *testing.T) {
	if got := Xterm256(Hex("#5f87af")); got != 67 {
		t.Errorf("cube color mapped to %d, want 67", got)
	}
	if got := Xterm256(Hex("#080808")); got != 232 {
		t.Errorf("grey mapped to %d, want 232", got)
	}
}
