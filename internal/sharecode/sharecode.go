// Package sharecode packs a tree into a short code like BTS-4K7QM-9MZP2-XWD8R-T3HCA.
//
// Layout, high bits first: 4-bit format version, then per row option (5 bits),
// color (4 bits) and seed (10 bits). That is 99 bits, padded to 100 so it
// fills 20 Crockford base32 characters.
package sharecode

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/HighSkai/bitsai/internal/parts"
)

const (
	alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"
	version  = 1
)

// Encode expects a valid tree (option < 32, color < 16, seed < 1024).
func Encode(t parts.Tree) string {
	v := big.NewInt(version)
	push := func(x, bits int) {
		v.Lsh(v, uint(bits)).Or(v, big.NewInt(int64(x)))
	}
	for _, p := range t {
		push(p.Option, 5)
		push(p.Color, 4)
		push(p.Seed, 10)
	}
	v.Lsh(v, 1)
	var b strings.Builder
	b.WriteString("BTS")
	for i := 19; i >= 0; i-- {
		if i%5 == 4 {
			b.WriteByte('-')
		}
		b.WriteByte(alphabet[new(big.Int).Rsh(v, uint(5*i)).Int64()&31])
	}
	return b.String()
}

// Decode reads a code, forgiving case, dashes and the usual Crockford look-alikes
// (I and L read as 1, O as 0). It does not check that the options exist.
func Decode(s string) (parts.Tree, error) {
	var t parts.Tree
	s = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), "-", ""))
	if len(s) == 23 && strings.HasPrefix(s, "BTS") {
		s = s[3:]
	}
	if len(s) != 20 {
		return t, fmt.Errorf("a share code has 20 characters after BTS-, got %d", len(s))
	}
	v := new(big.Int)
	for _, ch := range s {
		switch ch {
		case 'I', 'L':
			ch = '1'
		case 'O':
			ch = '0'
		}
		d := strings.IndexRune(alphabet, ch)
		if d < 0 {
			return t, fmt.Errorf("share code has an invalid character %q", ch)
		}
		v.Lsh(v, 5).Or(v, big.NewInt(int64(d)))
	}
	pop := func(bits int) int {
		x := new(big.Int).And(v, big.NewInt(1<<bits-1)).Int64()
		v.Rsh(v, uint(bits))
		return int(x)
	}
	pop(1)
	for i := len(t) - 1; i >= 0; i-- {
		t[i].Seed, t[i].Color, t[i].Option = pop(10), pop(4), pop(5)
	}
	if ver := pop(4); ver != version {
		return t, fmt.Errorf("share code format %d is not supported by this version of bitsai", ver)
	}
	return t, nil
}
