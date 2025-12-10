package bitmask

import (
	"iter"
	"math/bits"
)

// FromIndices builds a mask with the bits at the given indices set.
func FromIndices(indices []int) uint {
	var mask uint
	for _, idx := range indices {
		mask |= 1 << idx
	}

	return mask
}

// FromPattern builds a mask from a string, setting bit i where pattern[i] == on.
func FromPattern(pattern string, on byte) uint {
	var mask uint
	for i := range len(pattern) {
		if pattern[i] == on {
			mask |= 1 << i
		}
	}

	return mask
}

func Has(mask uint, idx int) bool {
	return mask&(1<<idx) != 0
}

func Count(mask uint) int {
	return bits.OnesCount(mask)
}

// Subsets yields every subset of n items as a mask, from 0 to 2^n - 1.
// Bit i of a subset is set when item i is part of it.
func Subsets(n int) iter.Seq[uint] {
	return func(yield func(uint) bool) {
		for subset := range uint(1) << n {
			if !yield(subset) {
				return
			}
		}
	}
}
