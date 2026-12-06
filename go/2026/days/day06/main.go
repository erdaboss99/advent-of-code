package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/erdaboss99/advent-of-code-utils/bfs"
	"github.com/erdaboss99/advent-of-code-utils/conversion"
	"github.com/erdaboss99/advent-of-code-utils/files"
	"github.com/erdaboss99/advent-of-code-utils/graph"
	"github.com/erdaboss99/advent-of-code-utils/points"
)

var realAnchors = [3]points.Point2{{X: 47, Y: 30}, {X: 29, Y: 59}, {X: 56, Y: 35}}

const realTarget = 2026

type cornerDistances struct {
	fromFirst  map[int]int
	fromSecond map[int]int
	span       int
}

func (d cornerDistances) position(id int) (points.Point2, bool) {
	first, fromFirst := d.fromFirst[id]
	second, fromSecond := d.fromSecond[id]
	if !fromFirst || !fromSecond {
		return points.Point2{}, false
	}
	// With corners at (0,0) and (span,0), the two distances are x+y and span-x+y.
	x := (first - second + d.span) / 2
	return points.Point2{X: x, Y: first - x}, true
}

func main() {
	start := time.Now()
	result1 := part1("input.txt")
	fmt.Printf("Part 1: %d (%v)\n", result1, time.Since(start))

	start = time.Now()
	result2 := part2("input.txt", realAnchors, realTarget)
	fmt.Printf("Part 2: %d,%d (%v)\n", result2.X, result2.Y, time.Since(start))
}

func part1(fileName string) int {
	distances := measureCorners(files.ReadLines(fileName))
	// In a square, only the center is one side-length from both adjacent corners.
	for id, distance := range distances.fromFirst {
		if distance == distances.span && distances.fromSecond[id] == distances.span {
			return id
		}
	}
	return 0
}

func part2(fileName string, anchors [3]points.Point2, target int) points.Point2 {
	distances := measureCorners(files.ReadLines(fileName))
	positions := [4]points.Point2{}
	for i, id := range [4]int{1, 2, 3, target} {
		position, ok := distances.position(id)
		if !ok {
			return points.Point2{}
		}
		positions[i] = position
	}
	return alignTarget(positions, anchors)
}

// alignTarget tries the eight orientations for the three anchors and the target.
func alignTarget(positions [4]points.Point2, anchors [3]points.Point2) points.Point2 {
	for reflected := range 2 {
		if reflected == 1 {
			for i := range positions {
				positions[i].X = -positions[i].X
			}
		}
		for range 4 {
			offset := points.Point2{
				X: anchors[0].X - positions[0].X,
				Y: anchors[0].Y - positions[0].Y,
			}
			if positions[1].Add(offset) == anchors[1] && positions[2].Add(offset) == anchors[2] {
				return positions[3].Add(offset)
			}
			for i := range positions {
				positions[i] = positions[i].RotateClockwise()
			}
		}
	}
	return points.Point2{}
}

func measureCorners(lines []string) cornerDistances {
	g := graph.Init[int]()
	for _, line := range lines {
		from, to, _ := strings.Cut(line, "-")
		id := conversion.IntFromString(from)
		for _, neighbor := range conversion.IntsFromString(to, ",") {
			g.AddEdge(graph.NewEdge(id, neighbor, 1))
		}
	}

	corners := []int{}
	for id := range g.Nodes() {
		if len(g.GetNeighbors(id)) == 2 {
			corners = append(corners, id)
		}
	}
	if len(corners) < 2 {
		return cornerDistances{}
	}
	firstSearch := bfs.Init(corners[0])
	fromFirst := firstSearch.Distances(g.GetNeighbors)
	second := corners[1]
	for _, corner := range corners[2:] {
		if fromFirst[corner] < fromFirst[second] {
			second = corner
		}
	}
	secondSearch := bfs.Init(second)
	return cornerDistances{
		fromFirst:  fromFirst,
		fromSecond: secondSearch.Distances(g.GetNeighbors),
		span:       fromFirst[second],
	}
}
