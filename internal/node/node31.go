package node

// Node31 holds up to 31 mappings in 512 bytes, with a byte-to-index table so a
// lookup is a single table read instead of a search.
//
// Meta word 0 is laid out as in Node13: frozen bit, last appended key byte
// (bits 8..15), length (bits 0..4). Words 1..32 are the table: word 1+b/8 holds
// eight 7-bit entries, entry b%8 at bit 7*(b%8), plus a frozen bit of its own at
// bit 63. An entry is the edge index plus one, so 0 means "unmapped". Words
// 33..63 are the 31 edges.
//
// The 7-bit entries are what make the layout fit: 256 entries of 8 bits would
// fill 32 words completely and leave no room for a frozen bit per CAS-able word.
// With 7 bits (5 would do) the table is still 32 words, and the node is exactly
// 1 + 32 + 31 = 64 words.
//
// Because the table is indexed by key byte, iteration is already in byte order;
// no sorting is needed.
type Node31 []uint64

const (
	cap31      = 31
	table31    = 1  // first table word
	edges31    = 33 // first edge word
	entryBits  = 7
	entryMask  = 1<<entryBits - 1
	entriesPer = 8
)

// Cap is the maximum number of mappings.
func (n Node31) Cap() int { return cap31 }

// Len is the number of mappings, including mappings whose edge is null.
func (n Node31) Len() int { return int(ld(&n[0]) & metaLenMask) }

// Lookup returns the edge word for key byte b, or nil if b has no mapping.
func (n Node31) Lookup(b byte) *uint64 {
	e := ld(&n[table31+int(b/entriesPer)]) >> (entryBits * uint(b%entriesPer)) & entryMask
	if e == 0 {
		return nil
	}

	return &n[edges31+e-1]
}

// Append adds a mapping for b, which must not be mapped yet, and returns its new
// null edge word. It returns nil if the node is full.
func (n Node31) Append(b byte) *uint64 {
	m := ld(&n[0])
	i := int(m & metaLenMask)
	if i == cap31 {
		return nil
	}
	w := table31 + int(b/entriesPer)
	st(&n[w], ld(&n[w])|uint64(i+1)<<(entryBits*uint(b%entriesPer))) // the entry was zero
	st(&n[0], m&^(metaLenMask|metaLastMask)|uint64(i+1)|uint64(b)<<metaLastShift)

	return &n[edges31+i]
}

// Each calls fn for every mapping in ascending key-byte order until fn returns
// false. The edge behind a mapping may be null.
func (n Node31) Each(fn func(b byte, slot *uint64) bool) {
	for w := 0; w < 32; w++ {
		word := ld(&n[table31+w]) &^ frozenBit
		if word == 0 {
			continue
		}

		for lane := 0; lane < entriesPer; lane++ {
			e := word >> (entryBits * uint(lane)) & entryMask
			if e != 0 && !fn(byte(w*entriesPer+lane), &n[edges31+e-1]) {
				return
			}
		}
	}
}
