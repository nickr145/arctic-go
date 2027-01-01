package node

// Node7 is the smallest node: one cache line, a one-word header holding the
// length and up to seven key bytes, and seven edge words. Appending a mapping is
// a single header write (a single CAS from M2 on).
//
// Key i lives in byte lane i of the header, and its edge is word 1+i. Keys are
// appended unsorted.
type Node7 []uint64

const (
	cap7      = 7
	len7Shift = 56
	len7Mask  = 0x7
)

// Cap is the maximum number of mappings.
func (n Node7) Cap() int { return cap7 }

// Len is the number of mappings, including mappings whose edge is null.
func (n Node7) Len() int { return int(ld(&n[0]) >> len7Shift & len7Mask) }

// Lookup returns the edge word for key byte b, or nil if b has no mapping.
func (n Node7) Lookup(b byte) *uint64 {
	h := ld(&n[0])
	i := find(h, b, int(h>>len7Shift&len7Mask))
	if i < 0 {
		return nil
	}
	return &n[1+i]
}

// Append adds a mapping for b, which must not be mapped yet, and returns its new
// null edge word. It returns nil if the node is full.
func (n Node7) Append(b byte) *uint64 {
	h := ld(&n[0])
	i := int(h >> len7Shift & len7Mask)
	if i == cap7 {
		return nil
	}
	h |= uint64(b) << (8 * uint(i)) // lane i was zero
	h += 1 << len7Shift             // len + 1 cannot carry: len <= 6 here
	st(&n[0], h)
	return &n[1+i]
}

// Each calls fn for every mapping in ascending key-byte order until fn returns
// false. The edge behind a mapping may be null.
func (n Node7) Each(fn func(b byte, slot *uint64) bool) {
	h := ld(&n[0])
	cnt := int(h >> len7Shift & len7Mask)
	var keys [13]byte
	for i := 0; i < cnt; i++ {
		keys[i] = byte(h >> (8 * uint(i)))
	}
	eachSorted(cnt, &keys, n[1:1+cap7], fn)
}
