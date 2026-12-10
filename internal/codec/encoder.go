// Package codec writes the compact binary form of spec.json and nf.json
// that ensip15 and nf embed. util.Decoder reads it back.
//
// A file is a list of unsigned symbols, written with a variable-width code
// (see Magic). Lists of codepoints are written as deltas, and sets are split
// into singletons and runs.
package codec

import (
	"fmt"
	"slices"
)

// Encoder collects symbols.
type Encoder struct {
	Symbols []int
}

// Symbol writes one unsigned integer.
func (e *Encoder) Symbol(x int) {
	if x < 0 {
		panic(fmt.Sprintf("codec: expected unsigned: %d", x))
	}
	e.Symbols = append(e.Symbols, x)
}

// String writes a length followed by the codepoints as signed deltas.
func (e *Encoder) String(s string) {
	v := []rune(s)
	e.Symbol(len(v))
	e.UnsortedDeltas(runesToInts(v))
}

// SortedAscending writes a strictly increasing list (without its length).
func (e *Encoder) SortedAscending(v []int) {
	prev := -1
	for _, x := range v {
		e.Symbol(x - prev - 1)
		prev = x
	}
}

// UnsortedDeltas writes any list (without its length) as signed deltas.
func (e *Encoder) UnsortedDeltas(v []int) {
	prev := -1
	for _, x := range v {
		e.Symbol(fromSigned(x - prev))
		prev = x
	}
}

// Unique writes a set: its singletons, then its runs as (start, length).
// The input does not need to be sorted, but must not contain duplicates.
func (e *Encoder) Unique(v []int) {
	v = slices.Clone(v)
	slices.Sort(v)
	if len(slices.Compact(slices.Clone(v))) != len(v) {
		panic("codec: expected unique")
	}
	var v1, vX, vS []int
	for i := 0; i < len(v); {
		j := i + 1
		for j < len(v) && v[j] == v[j-1]+1 {
			j++
		}
		if n := j - i; n == 1 {
			v1 = append(v1, v[i])
		} else {
			vX = append(vX, v[i])
			vS = append(vS, n)
		}
		i = j
	}
	e.Symbol(len(v1))
	e.SortedAscending(v1)
	e.Symbol(len(vX))
	e.SortedAscending(vX)
	e.UnsortedDeltas(vS)
}

// Tree writes a set of sequences as a trie: at each node, the sequences that
// end there, then the children, each followed by its subtree.
func (e *Encoder) Tree(seqs [][]int) {
	e.tree(seqs, 0)
}

func (e *Encoder) tree(seqs [][]int, depth int) {
	var leaves []int
	children := make(map[int][][]int)
	for _, v := range seqs {
		key := v[depth]
		if depth == len(v)-1 {
			leaves = append(leaves, key)
		} else {
			children[key] = append(children[key], v)
		}
	}
	slices.Sort(leaves)
	keys := sortedKeys(children)
	e.Symbol(len(leaves))
	e.SortedAscending(leaves)
	e.Symbol(len(keys))
	e.SortedAscending(keys)
	for _, key := range keys {
		e.tree(children[key], depth+1)
	}
}

func fromSigned(i int) int {
	if i < 0 {
		return ^(i << 1)
	}
	return i << 1
}

func runesToInts(v []rune) []int {
	u := make([]int, len(v))
	for i, x := range v {
		u[i] = int(x)
	}
	return u
}

func sortedKeys[V any](m map[int]V) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
