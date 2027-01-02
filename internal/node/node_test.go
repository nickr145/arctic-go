package node

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/nickr145/arctic-go/internal/edge"
)

var allTypes = []edge.Type{edge.TypeNode7, edge.TypeNode13, edge.TypeNode31, edge.TypeNode256}

func newNode(t edge.Type) Node { return Of(t, make([]uint64, slotWords[t])) }

// TestDispatcherMatchesSpecification runs every layout through the same checks
// via the type-tagged Node.
func TestDispatcherMatchesSpecification(t *testing.T) {
	r := rand.New(rand.NewPCG(11, 12))
	for _, typ := range allTypes {
		for _, order := range byteOrders(r) {
			n := newNode(typ)
			if n.Type() != typ {
				t.Fatalf("Type = %d, want %d", n.Type(), typ)
			}
			exerciseView(t, n, order, typ == edge.TypeNode256)
		}
	}
}

func TestOfRejectsWrongSizes(t *testing.T) {
	for _, typ := range allTypes {
		for _, words := range []int{0, 7, 15, 63, 255, 257} {
			if words == slotWords[typ] {
				continue
			}
			func() {
				defer func() {
					if recover() == nil {
						t.Errorf("Of(%d, %d words) did not panic", typ, words)
					}
				}()
				Of(typ, make([]uint64, words))
			}()
		}
	}
}

func TestSlotSizesMatchDesignDoc(t *testing.T) {
	for i, bytes := range []int{64, 128, 512, 2048} {
		if got := slotWords[i] * 8; got != bytes {
			t.Errorf("type %d slot is %d bytes, want %d", i, got, bytes)
		}
	}
}

func TestFits(t *testing.T) {
	cases := []struct {
		count int
		want  edge.Type
	}{
		{0, edge.TypeNode7}, {7, edge.TypeNode7},
		{8, edge.TypeNode13}, {13, edge.TypeNode13},
		{14, edge.TypeNode31}, {31, edge.TypeNode31},
		{32, edge.TypeNode256}, {256, edge.TypeNode256},
	}
	for _, c := range cases {
		if got := Fits(c.count); got != c.want {
			t.Errorf("Fits(%d) = %d, want %d", c.count, got, c.want)
		}
	}
}

// fill appends the given bytes to n; every edge is a value edge unless the byte
// is in nulls, which keeps the mapping but leaves its edge null.
func fill(t *testing.T, n Node, bs []byte, nulls map[byte]bool) {
	t.Helper()
	for i, b := range bs {
		p := n.Append(b)
		if p == nil {
			t.Fatalf("Append(%d) failed", b)
		}
		if !nulls[b] {
			Store(p, edge.Value(nil, edge.Handle(1000+i)))
		}
	}
}

type pair struct {
	b byte
	e edge.Edge
}

func pairs(n Node, includeNull bool) []pair {
	var out []pair
	n.Each(func(b byte, slot *uint64) bool {
		if e := edge.Load(slot); includeNull || !e.IsNull() {
			out = append(out, pair{b, e})
		}
		return true
	})
	return out
}

func TestLiveAndCopyLive(t *testing.T) {
	r := rand.New(rand.NewPCG(13, 14))
	for _, src := range allTypes {
		for _, count := range []int{0, 1, 5, 7, 13, 31} {
			if count > capacity[src] {
				continue
			}
			order := byteOrders(r)[2]
			bs := order[:count]
			nulls := map[byte]bool{}
			for _, b := range bs {
				if r.IntN(3) == 0 {
					nulls[b] = true
				}
			}
			s := newNode(src)
			fill(t, s, bs, nulls)
			live := count - len(nulls)
			if got := s.Live(); got != live {
				t.Fatalf("type %d, %d mappings, %d null: Live = %d, want %d", src, count, len(nulls), got, live)
			}

			for _, dstType := range allTypes {
				if capacity[dstType] < live {
					continue
				}
				d := newNode(dstType)
				if got := CopyLive(d, s); got != live {
					t.Fatalf("CopyLive copied %d, want %d", got, live)
				}
				want := pairs(s, false)
				if got := pairs(d, false); !slices.Equal(got, want) {
					t.Fatalf("copy %d -> %d: got %v, want %v", src, dstType, got, want)
				}
				if dstType != edge.TypeNode256 && d.Len() != live {
					t.Fatalf("destination keeps %d mappings, want only the %d live ones", d.Len(), live)
				}
				// Every live byte resolves through Lookup in the copy.
				for _, p := range want {
					if got := d.Lookup(p.b); got == nil || edge.Load(got) != p.e {
						t.Fatalf("Lookup(%d) in the copy is wrong", p.b)
					}
				}
			}
		}
	}
}

func TestCopyLivePanicsWhenDestinationIsTooSmall(t *testing.T) {
	s := newNode(edge.TypeNode31)
	bs := make([]byte, 10)
	for i := range bs {
		bs[i] = byte(i * 3)
	}
	fill(t, s, bs, nil)
	defer func() {
		if recover() == nil {
			t.Fatal("CopyLive into a Node7 holding ten mappings did not panic")
		}
	}()
	CopyLive(newNode(edge.TypeNode7), s)
}
