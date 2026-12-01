package sharecode

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/HighSkai/bitsai/internal/parts"
)

func TestRoundTrip(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for range 1000 {
		var tree parts.Tree
		for i := range tree {
			tree[i] = parts.Pick{Option: r.IntN(32), Color: r.IntN(16), Seed: r.IntN(1024)}
		}
		code := Encode(tree)
		if len(code) != len("BTS-4K7QM-9MZP2-XWD8R-T3HCA") {
			t.Fatalf("code %q has the wrong shape", code)
		}
		for _, in := range []string{code, strings.ToLower(code), strings.ReplaceAll(code[4:], "-", "")} {
			got, err := Decode(in)
			if err != nil || got != tree {
				t.Fatalf("Decode(%q) = %+v, %v; want %+v", in, got, err, tree)
			}
		}
	}
}

func TestDecodeRejects(t *testing.T) {
	for _, in := range []string{"", "BTS-4K7QM", "BTS-4K7QM-9MZP2-XWD8R-T3HCU", "BTS-00000-00000-00000-00000"} {
		if _, err := Decode(in); err == nil {
			t.Errorf("Decode(%q) accepted a bad code", in)
		}
	}
}
