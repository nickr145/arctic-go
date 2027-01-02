package node

import (
	"math/rand/v2"
	"testing"
)

func TestNode31(t *testing.T) {
	r := rand.New(rand.NewPCG(9, 10))
	for round := 0; round < 20; round++ {
		for _, order := range byteOrders(r) {
			for _, fill := range []int{0, 1, 2, 7, 8, 15, 16, 30, 31} {
				n := Node31(make([]uint64, 64))
				exerciseView(t, n, order[:fill], false)
				for w := 0; w < 33; w++ {
					if ld(&n[w])&frozenBit != 0 {
						t.Fatalf("word %d has the frozen bit set", w)
					}
				}
			}
		}
	}
}

func TestNode31TablePacking(t *testing.T) {
	n := Node31(make([]uint64, 64))
	n.Append(0)   // table word 1, entry 0   -> index 0, stored as 1
	n.Append(7)   // table word 1, entry 7   -> index 1, stored as 2
	n.Append(255) // table word 32, entry 7  -> index 2, stored as 3
	if got, want := ld(&n[1]), uint64(1)|uint64(2)<<(7*7); got != want {
		t.Errorf("table word 1 = %#x, want %#x", got, want)
	}
	if got, want := ld(&n[32]), uint64(3)<<(7*7); got != want {
		t.Errorf("table word 32 = %#x, want %#x", got, want)
	}
	if got, want := ld(&n[0]), uint64(3)|uint64(255)<<8; got != want {
		t.Errorf("meta = %#x, want %#x", got, want)
	}
	// Table entries must never reach bit 56 or above, which stay free for flags.
	for w := 1; w <= 32; w++ {
		if ld(&n[w])>>56 != 0 {
			t.Errorf("table word %d uses bits 56..63: %#x", w, ld(&n[w]))
		}
	}
}

func TestNode31IsExactlyFiveHundredTwelveBytes(t *testing.T) {
	// 1 meta word + 32 table words + 31 edge words.
	if words := 1 + 32 + cap31; words*8 != 512 {
		t.Fatalf("Node31 layout is %d bytes, want 512", words*8)
	}
}
