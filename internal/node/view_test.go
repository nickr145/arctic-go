package node

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/nickr145/arctic-go/internal/edge"
)

// view is what every node layout offers. exerciseView drives any of them
// through the same checks, so each layout is tested against one specification.
type view interface {
	Lookup(b byte) *uint64
	Append(b byte) *uint64
	Each(fn func(b byte, slot *uint64) bool)
	Len() int
	Cap() int
}

// byteOrders returns key-byte insertion orders that include the awkward bytes
// 0 (equal to the zero padding of unused lanes) and 255.
func byteOrders(r *rand.Rand) [][]byte {
	asc, desc, rnd := make([]byte, 256), make([]byte, 256), make([]byte, 256)
	for i := range asc {
		asc[i], desc[i] = byte(i), byte(255-i)
	}
	for i, p := range r.Perm(256) {
		rnd[i] = byte(p)
	}
	return [][]byte{asc, desc, rnd}
}

// exerciseView appends up to Cap() mappings in the given byte order and checks
// Lookup, Len, Append-when-full and sorted Each after every step. total marks a
// total map (Node256), where an unmapped byte looks up as a null edge instead of
// as nil.
func exerciseView(t *testing.T, v view, order []byte, total bool) {
	t.Helper()
	n := min(v.Cap(), len(order))
	slots := map[byte]*uint64{}
	want := map[byte]edge.Edge{}

	for i := 0; i < n; i++ {
		b := order[i]
		p := v.Append(b)
		if p == nil {
			t.Fatalf("Append(%d) returned nil at %d of %d mappings", b, i, v.Cap())
		}
		if edge.Load(p) != 0 {
			t.Fatalf("Append(%d) did not return a null edge", b)
		}
		for ob, op := range slots {
			if op == p {
				t.Fatalf("Append(%d) reused the edge word of byte %d", b, ob)
			}
		}
		e := edge.Value(nil, edge.Handle(i+1))
		Store(p, e)
		slots[b], want[b] = p, e

		if !total && v.Len() != i+1 {
			t.Fatalf("Len = %d after %d appends", v.Len(), i+1)
		}
		for ab, ap := range slots {
			if got := v.Lookup(ab); got != ap {
				t.Fatalf("Lookup(%d) = %p, want %p (after %d appends)", ab, got, ap, i+1)
			}
			if edge.Load(ap) != want[ab] {
				t.Fatalf("edge for byte %d changed to %#x", ab, uint64(edge.Load(ap)))
			}
		}
	}

	// Bytes that were never appended.
	for b := 0; b < 256; b++ {
		if _, ok := slots[byte(b)]; ok {
			continue
		}
		got := v.Lookup(byte(b))
		switch {
		case total && (got == nil || edge.Load(got) != 0):
			t.Fatalf("Lookup(%d) on a total map = %p, want a null edge", b, got)
		case !total && got != nil:
			t.Fatalf("Lookup(%d) = %p for a byte that was never appended", b, got)
		}
	}

	// A full small node refuses another mapping.
	if !total && n == v.Cap() {
		for b := 0; b < 256; b++ {
			if _, ok := slots[byte(b)]; !ok {
				if v.Append(byte(b)) != nil {
					t.Fatalf("Append(%d) succeeded on a full node", b)
				}
				break
			}
		}
	}

	// Each visits mappings in ascending byte order, with the right edge words.
	var seen []byte
	v.Each(func(b byte, slot *uint64) bool {
		seen = append(seen, b)
		if w, ok := want[b]; ok {
			if slot != slots[b] || edge.Load(slot) != w {
				t.Fatalf("Each yielded the wrong edge word for byte %d", b)
			}
		} else if !total {
			t.Fatalf("Each yielded unmapped byte %d", b)
		} else if edge.Load(slot) != 0 {
			t.Fatalf("Each yielded a non-null edge for unmapped byte %d", b)
		}
		return true
	})
	if !slices.IsSorted(seen) {
		t.Fatalf("Each is not in ascending order: %v", seen)
	}
	wantLen := len(slots)
	if total {
		wantLen = 256
	}
	if len(seen) != wantLen {
		t.Fatalf("Each yielded %d mappings, want %d", len(seen), wantLen)
	}

	// Each stops when fn returns false.
	calls := 0
	v.Each(func(byte, *uint64) bool { calls++; return calls < 3 })
	if calls != min(3, wantLen) {
		t.Fatalf("Each made %d calls after fn returned false on the third", calls)
	}
}
