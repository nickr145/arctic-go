package node

import (
	"math/rand/v2"
	"testing"
)

// naiveFind is the obvious loop that find must agree with.
func naiveFind(x uint64, b byte, n int) int {
	for i := 0; i < n; i++ {
		if byte(x>>(8*uint(i))) == b {
			return i
		}
	}
	return -1
}

func TestFindAgainstNaive(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for i := 0; i < 2_000_000; i++ {
		x := r.Uint64()
		// Make duplicates, zeros and 0xFF common: SWAR tricks fail on those.
		switch r.IntN(4) {
		case 0:
			x &= 0x0F0F0F0F0F0F0F0F
		case 1:
			x |= 0xF0F0F0F0F0F0F0F0
		case 2:
			x &= 0x00FF00FF00FF00FF
		}
		b := byte(r.Uint32())
		if r.IntN(3) == 0 {
			b = byte(x >> (8 * uint(r.IntN(8)))) // a byte that is present
		}
		n := r.IntN(8) // 0..7
		if got, want := find(x, b, n), naiveFind(x, b, n); got != want {
			t.Fatalf("find(%#x, %#x, %d) = %d, want %d", x, b, n, got, want)
		}
	}
}

func TestFindIgnoresTopLaneAndPadding(t *testing.T) {
	// The top lane holds flags, so a flag value equal to b must not match, and
	// zero padding beyond n must not match b == 0.
	x := uint64(0xAB)<<56 | 0x0102
	if got := find(x, 0xAB, 7); got != -1 {
		t.Errorf("matched the top lane: %d", got)
	}
	if got := find(x, 0, 2); got != -1 {
		t.Errorf("matched zero padding beyond n: %d", got)
	}
	if got := find(x, 0, 7); got != 2 {
		t.Errorf("find(.., 0, 7) = %d, want 2 (first padding lane inside n)", got)
	}
	if got := find(0, 0, 0); got != -1 {
		t.Errorf("n = 0 matched: %d", got)
	}
}
