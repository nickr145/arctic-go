package node

// Node13 holds up to 13 mappings in 128 bytes: a meta word, two words of key
// bytes (7 + 6 lanes) and 13 edge words. A one-word header cannot hold 13 key
// bytes plus a length, so the keys are split over two words, each with its own
// frozen bit. From M2 on an append is two CASes with helping, as for Arctic's
// Node47.
//
// Meta word: frozen bit 63, last appended key byte in bits 8..15 (the field the
// helping protocol uses to detect an append that stopped halfway), length in bits
// 0..4. Key i lives in lane i of word 1 (i < 7) or lane i-7 of word 2, and its
// edge is word 3+i. Keys are appended unsorted.
type Node13 []uint64

const (
	cap13 = 13

	// fields of the meta word, shared by Node13 and Node31
	metaLenMask   uint64 = 0x1F
	metaLastShift        = 8
	metaLastMask  uint64 = 0xFF << metaLastShift
)

// Cap is the maximum number of mappings.
func (n Node13) Cap() int { return cap13 }

// Len is the number of mappings, including mappings whose edge is null.
func (n Node13) Len() int { return int(ld(&n[0]) & metaLenMask) }

// Lookup returns the edge word for key byte b, or nil if b has no mapping.
func (n Node13) Lookup(b byte) *uint64 {
	cnt := n.Len()

	if i := find(ld(&n[1]), b, min(cnt, 7)); i >= 0 {
		return &n[3+i]
	}

	if cnt > 7 {
		if i := find(ld(&n[2]), b, cnt-7); i >= 0 {
			return &n[3+7+i]
		}
	}

	return nil
}

// Append adds a mapping for b, which must not be mapped yet, and returns its new
// null edge word. It returns nil if the node is full.
func (n Node13) Append(b byte) *uint64 {
	m := ld(&n[0])
	i := int(m & metaLenMask)

	if i == cap13 {
		return nil
	}

	w, lane := 1, i
	if i >= 7 {
		w, lane = 2, i-7
	}

	st(&n[w], ld(&n[w])|uint64(b)<<(8*uint(lane))) // the lane was zero
	st(&n[0], m&^(metaLenMask|metaLastMask)|uint64(i+1)|uint64(b)<<metaLastShift)

	return &n[3+i]
}

// Each calls fn for every mapping in ascending key-byte order until fn returns
// false. The edge behind a mapping may be null.
func (n Node13) Each(fn func(b byte, slot *uint64) bool) {
	cnt := n.Len()
	k1, k2 := ld(&n[1]), ld(&n[2])
	var keys [13]byte

	for i := 0; i < cnt; i++ {
		if i < 7 {
			keys[i] = byte(k1 >> (8 * uint(i)))
		} else {
			keys[i] = byte(k2 >> (8 * uint(i-7)))
		}
	}

	eachSorted(cnt, &keys, n[3:3+cap13], fn)
}
