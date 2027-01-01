// Package node implements the four node layouts of the arena variant: Node7,
// Node13, Node31 and Node256. A node is a view over the words of one arena slot.
//
// Every node maps key bytes to edge words and hands out *uint64 pointers to
// those words, so the caller can load and CAS an edge in place. Nodes know
// nothing about the tree above them: prefixes and child types live in the
// parent edge.
//
// Layouts follow the design document (all words are 64-bit and fit sync/atomic):
//
//	Node7    64 B   word 0: header   frozen | len(3 bits, 56..58) | 7 key bytes (0..55)
//	                words 1..7: edges
//	Node13   128 B  word 0: meta     frozen | last (8..15) | len (0..4)
//	                words 1,2: key bytes, 7 + 6, each word with its own frozen bit
//	                words 3..15: edges
//	Node31   512 B  word 0: meta     frozen | last (8..15) | len (0..4)
//	                words 1..32: byte->index table, 8 entries of 7 bits per word,
//	                             each word with its own frozen bit
//	                words 33..63: edges
//	Node256  2 KiB  words 0..255: edges (a total map; no header)
//
// M1 is single-threaded, so appends are plain stores of the new header or meta
// word. The frozen bit is reserved in every CAS-able word and never set here;
// the two-CAS append with helping (Node13, Node31) arrives with M2, which is also
// where the open question about its layout gets settled.
package node

import (
	"math/bits"
	"sync/atomic"

	"github.com/nickr145/arctic-go/internal/edge"
)

const (
	// frozenBit is reserved in every CAS-able word of every node.
	frozenBit    uint64 = 1 << 63
	keyBytesMask uint64 = 1<<56 - 1
	ones         uint64 = 0x0101010101010101
	low7         uint64 = 0x7F7F7F7F7F7F7F7F
)

func ld(p *uint64) uint64    { return atomic.LoadUint64(p) }
func st(p *uint64, v uint64) { atomic.StoreUint64(p, v) }

// Store writes e into an edge word that no other goroutine can see yet, such as
// a slot just returned by Append on a node that is still local.
func Store(slot *uint64, e edge.Edge) { st(slot, uint64(e)) }

// find returns the index of the first of the lowest n byte lanes of x that
// equals b, or -1. It examines all lanes at once (SIMD within a register): XOR
// turns matching lanes into zero bytes, and an exact zero-byte detector marks
// them without false positives. The top lane of x (flags such as the frozen
// bit) is ignored. n must be at most 7.

func find(x uint64, b byte, n int) int {
	if n == 0 {
		return -1
	}
	v := x&keyBytesMask ^ uint64(b)*ones
	zero := ^((v&low7 + low7) | v | low7) // 0x80 in exactly the zero lanes
	zero &= 1<<(8*uint64(n)) - 1

	if zero == 0 {
		return -1
	}

	return bits.TrailingZeros64(zero) >> 3
}

// eachSorted calls fn for the cnt unsorted entries, in ascending key order. The
// small nodes append keys unsorted, so ordered iteration sorts a local copy.
func eachSorted(cnt int, keys *[13]byte, edges []uint64, fn func(b byte, slot *uint64) bool) {
	var order [13]uint8

	for i := 0; i < cnt; i++ {
		j := i
		for j > 0 && keys[order[j-1]] > keys[i] {
			order[j] = order[j-1]
			j--
		}
		order[j] = uint8(i)
	}

	for _, i := range order[:cnt] {
		if !fn(keys[i], &edges[i]) {
			return
		}
	}
}
