package node

import (
	"fmt"

	"github.com/nickr145/arctic-go/internal/edge"
)

// Node is a type-tagged view of one arena slot. The tag comes from the parent
// edge, so a reader knows the layout before loading the node.
type Node struct {
	typ edge.Type
	w   []uint64
}

var (
	capacity  = [4]int{cap7, cap13, cap31, 256}
	slotWords = [4]int{8, 16, 64, 256}
)

// Of returns the node of type t stored in w, the words of an arena slot of the
// matching size class.
func Of(t edge.Type, w []uint64) Node {
	if int(t) >= len(slotWords) || len(w) != slotWords[t] {
		panic(fmt.Sprintf("node: type %d needs %d words, got %d", t, slotWords[min(int(t), 3)], len(w)))
	}
	return Node{t, w}
}

// Type returns the node's layout.
func (n Node) Type() edge.Type { return n.typ }

// Cap is the maximum number of mappings.
func (n Node) Cap() int { return capacity[n.typ] }

// Len is the number of mappings, including mappings whose edge is null. For a
// Node256 it is always 256.
func (n Node) Len() int {
	switch n.typ {
	case edge.TypeNode7:
		return Node7(n.w).Len()
	case edge.TypeNode13:
		return Node13(n.w).Len()
	case edge.TypeNode31:
		return Node31(n.w).Len()
	}
	return 256
}

// Lookup returns the edge word for key byte b, or nil if b has no mapping. A
// Node256 always returns a word, which is null if the byte has no child.
func (n Node) Lookup(b byte) *uint64 {
	switch n.typ {
	case edge.TypeNode7:
		return Node7(n.w).Lookup(b)
	case edge.TypeNode13:
		return Node13(n.w).Lookup(b)
	case edge.TypeNode31:
		return Node31(n.w).Lookup(b)
	}
	return Node256(n.w).Lookup(b)
}

// Append adds a mapping for b, which must not be mapped yet, and returns its
// null edge word, or nil if the node is full (never for a Node256).
func (n Node) Append(b byte) *uint64 {
	switch n.typ {
	case edge.TypeNode7:
		return Node7(n.w).Append(b)
	case edge.TypeNode13:
		return Node13(n.w).Append(b)
	case edge.TypeNode31:
		return Node31(n.w).Append(b)
	}
	return Node256(n.w).Append(b)
}

// Each calls fn for every mapping in ascending key-byte order until fn returns
// false. The edge behind a mapping may be null; a Node256 visits all 256 bytes.
func (n Node) Each(fn func(b byte, slot *uint64) bool) {
	switch n.typ {
	case edge.TypeNode7:
		Node7(n.w).Each(fn)
	case edge.TypeNode13:
		Node13(n.w).Each(fn)
	case edge.TypeNode31:
		Node31(n.w).Each(fn)
	default:
		Node256(n.w).Each(fn)
	}
}

// Live counts the mappings whose edge is not null.
func (n Node) Live() int {
	live := 0
	n.Each(func(_ byte, slot *uint64) bool {
		if !edge.Load(slot).IsNull() {
			live++
		}
		return true
	})
	return live
}

// Fits returns the smallest node type that can hold count mappings.
func Fits(count int) edge.Type {
	switch {
	case count <= cap7:
		return edge.TypeNode7
	case count <= cap13:
		return edge.TypeNode13
	case count <= cap31:
		return edge.TypeNode31
	}
	return edge.TypeNode256
}

// CopyLive appends every mapping of src whose edge is not null to the empty node
// dst, in ascending key order, and returns how many it copied. It is the body of
// node replacement: mappings with null edges are dropped on the way. It panics
// if dst runs out of room.
func CopyLive(dst, src Node) int {
	copied := 0
	src.Each(func(b byte, slot *uint64) bool {
		e := edge.Load(slot)
		if e.IsNull() {
			return true
		}
		p := dst.Append(b)
		if p == nil {
			panic("node: CopyLive destination is full")
		}
		Store(p, e)
		copied++
		return true
	})
	return copied
}
