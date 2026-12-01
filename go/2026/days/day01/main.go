package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/erdaboss99/advent-of-code-utils/arrays"
	"github.com/erdaboss99/advent-of-code-utils/conversion"
	"github.com/erdaboss99/advent-of-code-utils/files"
	"github.com/erdaboss99/advent-of-code-utils/math"
)

func main() {
	start := time.Now()
	result1 := part1("input.txt")
	fmt.Printf("Part 1: %d (%v)\n", result1, time.Since(start))

	start = time.Now()
	result2 := part2("input.txt")
	fmt.Printf("Part 2: %d (%v)\n", result2, time.Since(start))
}

func part1(fileName string) int {
	idsByCount := sortIDsByCount(parseIDs(fileName))

	return math.Prod(idsByCount[len(idsByCount)-3:])
}

func part2(fileName string) int {
	idsByCount := sortIDsByCount(parseIDs(fileName))

	return math.Prod(idsByCount[:3])
}

// sortIDsByCount returns the unique ids ordered from least to most common.
func sortIDsByCount(ids []int) []int {
	counts := arrays.Counts(ids)

	uniqueIDs := slices.Collect(maps.Keys(counts))
	slices.SortFunc(uniqueIDs, func(a, b int) int {
		return cmp.Compare(counts[a], counts[b])
	})

	return uniqueIDs
}

func parseIDs(fileName string) []int {
	lines := files.ReadLines(fileName)
	ids := make([]int, len(lines))

	for i, line := range lines {
		ids[i] = conversion.IntFromString(line)
	}

	return ids
}
