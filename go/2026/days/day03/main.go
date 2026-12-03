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
	return countSquares(grid.FromSlice(files.ReadLines(fileName)), false)
}

func part2(fileName string) int {
	return countSquares(grid.FromSlice(files.ReadLines(fileName)), true)
}

// countSquares counts the squares whose four corners are all trees. Walking a
// square clockwise, exactly one of its edges points right-and-down (dx > 0,
// dy >= 0), so trying every such edge from every tree counts each square once.
// Without rotation only horizontal edges (dy == 0) are tried.
func countSquares(forest grid.Grid, rotated bool) int {
	width, height := forest.GetDimensions()
	maxDy := 0
	if rotated {
		maxDy = height - 1
	}
	count := 0

	for y := range height {
		for x := range width {
			corner := points.Point2{X: x, Y: y}
			if !forest.IsValueAt(corner, tree) {
				continue
			}

			for dy := 0; dy <= maxDy; dy++ {
				for dx := 1; dx < width; dx++ {
					edge := points.Point2{X: dx, Y: dy}
					side := edge.RotateClockwise()
					next := corner.Add(edge)
					opposite := next.Add(side)
					last := corner.Add(side)

					if isTree(forest, next) && isTree(forest, opposite) && isTree(forest, last) {
						count++
					}
				}
			}
		}
	}

	return count
}

func isTree(forest grid.Grid, p points.Point2) bool {
	return forest.IsInside(p) && forest.IsValueAt(p, tree)
}
