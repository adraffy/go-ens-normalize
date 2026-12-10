package util

import (
	"iter"
	"slices"
)

// RuneSet is an immutable set of codepoints.
type RuneSet struct {
	sorted []rune
}

func NewRuneSetFromInts(v []int) RuneSet {
	sorted := make([]rune, len(v))
	for i, x := range v {
		sorted[i] = rune(x)
	}
	slices.Sort(sorted)
	return RuneSet{slices.Compact(sorted)}
}

func NewRuneSetFromKeys[T any](m map[rune]T) RuneSet {
	sorted := make([]rune, 0, len(m))
	for x := range m {
		sorted = append(sorted, x)
	}
	slices.Sort(sorted)
	return RuneSet{sorted}
}

func (set RuneSet) Contains(cp rune) bool {
	_, exists := slices.BinarySearch(set.sorted, cp)
	return exists
}

func (set RuneSet) Size() int {
	return len(set.sorted)
}

func (set RuneSet) Filter(fn func(cp rune) bool) RuneSet {
	v := make([]rune, 0, len(set.sorted))
	for _, x := range set.sorted {
		if fn(x) {
			v = append(v, x)
		}
	}
	return RuneSet{v}
}

// All iterates the codepoints in ascending order.
func (set RuneSet) All() iter.Seq[rune] {
	return slices.Values(set.sorted)
}

// ToArray returns the codepoints in ascending order.
func (set RuneSet) ToArray() []rune {
	return slices.Clone(set.sorted)
}
