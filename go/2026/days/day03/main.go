package main

import (
	"fmt"
	"time"

	"github.com/erdaboss99/advent-of-code-utils/files"
	"github.com/erdaboss99/advent-of-code-utils/grid"
	"github.com/erdaboss99/advent-of-code-utils/points"
)

const tree = '#'

func main() {
	start := time.Now()
	result1 := part1("input.txt")
	fmt.Printf("Part 1: %d (%v)\n", result1, time.Since(start))

	start = time.Now()
	result2 := part2("input.txt")
	fmt.Printf("Part 2: %d (%v)\n", result2, time.Since(start))
}

func part1(fileName string) int {
	return countSquares(grid.FromSlice(files.ReadLines(fileName)))
}

func part2(fileName string) int {
	return 0
}

// countSquares counts the grid-aligned squares whose four corners are all
// trees, using each tree as the top-left corner and trying every size.
func countSquares(forest grid.Grid) int {
	width, height := forest.GetDimensions()
	count := 0

	for y := range height {
		for x := range width {
			if !forest.IsValueAt(points.Point2{X: x, Y: y}, tree) {
				continue
			}

			for size := 1; x+size < width && y+size < height; size++ {
				if forest.IsValueAt(points.Point2{X: x + size, Y: y}, tree) &&
					forest.IsValueAt(points.Point2{X: x, Y: y + size}, tree) &&
					forest.IsValueAt(points.Point2{X: x + size, Y: y + size}, tree) {
					count++
				}
			}
		}
	}

	return count
}
