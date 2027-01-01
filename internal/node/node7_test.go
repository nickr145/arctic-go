package node

import (
	"math/rand/v2"
	"testing"
)

func TestNode7(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for round := 0; round < 50; round++ {
		for _, order := range byteOrders(r) {
			for fill := 0; fill <= cap7; fill++ { // empty, partial and full nodes
				n := Node7(make([]uint64, 8))
				exerciseView(t, n, order[:fill], false)
				if ld(&n[0])&frozenBit != 0 {
					t.Fatal("header has the frozen bit set")
				}
			}
		}
	}
}

func TestNode7HeaderLayout(t *testing.T) {
	n := Node7(make([]uint64, 8))
	n.Append(0xAA)
	n.Append(0x00)
	n.Append(0xFF)
	// keys in lanes 0..2, len 3 in bits 56..58, nothing else set
	want := uint64(0xAA) | 0x00<<8 | 0xFF<<16 | 3<<56
	if got := ld(&n[0]); got != want {
		t.Fatalf("header = %#x, want %#x", got, want)
	}
}

// TestNode7ZeroKeyIsNotPadding checks the awkward case: key byte 0 is the same
// as an unused lane, so only the length distinguishes them.
func TestNode7ZeroKeyIsNotPadding(t *testing.T) {
	n := Node7(make([]uint64, 8))
	if n.Lookup(0) != nil {
		t.Fatal("empty node maps byte 0")
	}
	n.Append(5)
	if n.Lookup(0) != nil {
		t.Fatal("byte 0 found through zero padding")
	}
	p := n.Append(0)
	if n.Lookup(0) != p {
		t.Fatal("explicitly appended byte 0 not found")
	}
}
