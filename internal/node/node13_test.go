package node

import (
	"math/rand/v2"
	"testing"
)

func TestNode13(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	for round := 0; round < 30; round++ {
		for _, order := range byteOrders(r) {
			for fill := 0; fill <= cap13; fill++ { // crosses the 7-key word boundary
				n := Node13(make([]uint64, 16))
				exerciseView(t, n, order[:fill], false)
				for w := 0; w < 3; w++ {
					if ld(&n[w])&frozenBit != 0 {
						t.Fatalf("word %d has the frozen bit set", w)
					}
				}
			}
		}
	}
}

func TestNode13Layout(t *testing.T) {
	n := Node13(make([]uint64, 16))
	for i := 0; i < 9; i++ {
		n.Append(byte(0xA0 + i))
	}
	// keys 0..6 in word 1, keys 7..8 in lanes 0..1 of word 2
	var k1 uint64
	for i := 0; i < 7; i++ {
		k1 |= uint64(0xA0+i) << (8 * uint(i))
	}
	if got := ld(&n[1]); got != k1 {
		t.Errorf("key word 1 = %#x, want %#x", got, k1)
	}
	if got, want := ld(&n[2]), uint64(0xA7)|uint64(0xA8)<<8; got != want {
		t.Errorf("key word 2 = %#x, want %#x", got, want)
	}
	// len 9 in bits 0..4, last appended byte 0xA8 in bits 8..15
	if got, want := ld(&n[0]), uint64(9)|uint64(0xA8)<<8; got != want {
		t.Errorf("meta = %#x, want %#x", got, want)
	}
}

func TestNode13ZeroKeyIsNotPadding(t *testing.T) {
	n := Node13(make([]uint64, 16))
	for i := 1; i <= 8; i++ { // fill word 1 and start word 2 with nonzero bytes
		n.Append(byte(i))
	}
	if n.Lookup(0) != nil {
		t.Fatal("byte 0 found through zero padding in the second key word")
	}
	p := n.Append(0)
	if n.Lookup(0) != p {
		t.Fatal("explicitly appended byte 0 not found")
	}
}
