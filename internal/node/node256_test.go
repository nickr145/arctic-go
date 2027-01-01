package node

import (
	"math/rand/v2"
	"testing"
)

func TestNode256(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	for _, order := range byteOrders(r) {
		exerciseView(t, Node256(make([]uint64, 256)), order, true)
	}
}

func TestNode256IsExactlyTwoKiB(t *testing.T) {
	// 256 edge words and no header: the type tag lives in the parent edge.
	if got := len(make(Node256, 256)) * 8; got != 2048 {
		t.Fatalf("Node256 is %d bytes, want 2048", got)
	}
}
