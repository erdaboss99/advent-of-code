package arrays

import (
	"cmp"
	"slices"
)

func FindMaxWithIndex[T cmp.Ordered](arr []T) (maxVal T, maxIdx int) {
	if len(arr) == 0 {
		panic("array is empty")
	}

	maxVal = slices.Max(arr)
	maxIdx = slices.Index(arr, maxVal)
	return
}

// Counts returns how many times each value occurs in arr.
func Counts[T comparable](arr []T) map[T]int {
	counts := make(map[T]int, len(arr))

	for _, val := range arr {
		counts[val]++
	}

	return counts
}
