package node

// Node256 is a total map from key byte to edge: 256 edge words and no header.
// Its type tag lives in the parent edge, and every edge word carries its own
// frozen bit, so there is nothing else to store. At 2 KiB it is half the size of
// the paper's 128-bit-edge Node256.
//
// A null edge is how "no child" is spelled; there is no separate notion of an
// unmapped byte.
type Node256 []uint64

// Cap is the number of mappings; a Node256 never fills up.
func (n Node256) Cap() int { return 256 }

// Len is 256: every byte is mapped.
func (n Node256) Len() int { return 256 }

// Lookup returns the edge word for b. It is never nil; the edge may be null.
func (n Node256) Lookup(b byte) *uint64 { return &n[b] }

// Append returns the edge word for b. A Node256 needs no append step, so this is
// Lookup, and it never returns nil.
func (n Node256) Append(b byte) *uint64 { return &n[b] }

// Each calls fn for all 256 bytes in ascending order until fn returns false.
// Callers skip null edges.
func (n Node256) Each(fn func(b byte, slot *uint64) bool) {
	for b := range n {
		if !fn(byte(b), &n[b]) {
			return
		}
	}
}
