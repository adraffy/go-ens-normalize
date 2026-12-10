package codec

import (
	"fmt"
	"math/bits"
	"slices"
)

// Magic is a variable-width code for unsigned integers: bucket i holds the
// next 1<<Widths[i] values, and a value in bucket i is written as i one-bits,
// a zero-bit (except in the last bucket), then Widths[i] bits.
type Magic struct {
	Widths []int
}

// Encode writes the widths (as unary deltas) followed by the symbols.
func (m Magic) Encode(symbols []int) ([]byte, error) {
	if len(m.Widths) == 0 || m.Widths[0] < 1 {
		return nil, fmt.Errorf("codec: invalid widths: %v", m.Widths)
	}
	var w bitWriter
	prev := 0
	for _, x := range m.Widths {
		if x <= prev {
			return nil, fmt.Errorf("codec: widths must increase: %v", m.Widths)
		}
		w.unary(x - prev)
		prev = x
	}
	w.unary(0)
	last := len(m.Widths) - 1
outer:
	for _, x := range symbols {
		for i, width := range m.Widths {
			if n := 1 << width; x < n {
				w.repeat(i, true)
				if i < last {
					w.bit(false)
				}
				w.binary(x, width)
				continue outer
			} else {
				x -= n
			}
		}
		return nil, fmt.Errorf("codec: symbol too large for %v", m.Widths)
	}
	return w.bytes(), nil
}

// OptimalMagic returns the widths that encode symbols in the fewest bits.
// It searches every increasing list of widths up to one more than the bit
// length of the largest symbol.
func OptimalMagic(symbols []int) Magic {
	// distinct symbols and how many are >= each one
	sorted := slices.Clone(symbols)
	slices.Sort(sorted)
	values := slices.Compact(slices.Clone(sorted))
	above := make([]int, len(values)+1) // above[i] = count of symbols >= values[i]
	for i, j := len(values)-1, len(sorted); i >= 0; i-- {
		k := j
		for k > 0 && sorted[k-1] == values[i] {
			k--
		}
		above[i] = above[i+1] + (j - k)
		j = k
	}
	countAtLeast := func(x int) int {
		i, _ := slices.BinarySearch(values, x)
		return above[i]
	}
	maxValue := 0
	if len(values) > 0 {
		maxValue = values[len(values)-1]
	}
	maxWidth := bits.Len(uint(maxValue)) + 1

	best := -1
	var bestWidths []int
	var path []int
	// start: first value in this bucket, i: bucket index, cost: bits so far
	var search func(start, i, cost, prev int)
	search = func(start, i, cost, prev int) {
		if best >= 0 && cost >= best {
			return
		}
		rest := countAtLeast(start)
		for w := prev + 1; w <= maxWidth; w++ {
			header := cost + (w - prev) + 1
			end := start + 1<<w
			if end > maxValue {
				// last bucket: no terminating zero-bit
				total := header + 1 + rest*(i+w) // +1 for the header's final unary(0)
				if best < 0 || total < best {
					best = total
					bestWidths = append(slices.Clone(path), w)
				}
				continue // more buckets would be empty
			}
			inside := rest - countAtLeast(end)
			path = append(path, w)
			search(end, i+1, header+inside*(i+1+w), w)
			path = path[:len(path)-1]
		}
	}
	search(0, 0, 0, 0)
	return Magic{bestWidths}
}

type bitWriter struct {
	buf   []byte
	value byte
	width uint
}

func (w *bitWriter) bit(x bool) {
	if x {
		w.value |= 1 << w.width
	}
	w.width++
	if w.width == 8 {
		w.buf = append(w.buf, w.value)
		w.value = 0
		w.width = 0
	}
}

func (w *bitWriter) repeat(n int, x bool) {
	for range n {
		w.bit(x)
	}
}

func (w *bitWriter) unary(n int) {
	w.repeat(n, true)
	w.bit(false)
}

func (w *bitWriter) binary(x, width int) {
	for b := width - 1; b >= 0; b-- {
		w.bit(x&(1<<b) != 0)
	}
}

func (w *bitWriter) bytes() []byte {
	for w.width != 0 {
		w.bit(false)
	}
	return w.buf
}
