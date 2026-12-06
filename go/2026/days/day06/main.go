package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/erdaboss99/advent-of-code-utils/bfs"
	"github.com/erdaboss99/advent-of-code-utils/conversion"
	"github.com/erdaboss99/advent-of-code-utils/files"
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
	wires := map[int][]int{}
	for _, line := range files.ReadLines(fileName) {
		from, to, _ := strings.Cut(line, "-")
		id := conversion.IntFromString(from)
		for _, neighbor := range conversion.IntsFromString(to, ",") {
			wires[id] = append(wires[id], neighbor)
			wires[neighbor] = append(wires[neighbor], id)
		}
	}
	neighbors := func(id int) []int { return wires[id] }

	corners := []int{}
	for id, connected := range wires {
		if len(connected) == 2 {
			corners = append(corners, id)
		}
	}
	if len(corners) < 2 {
		return 0
	}
	firstSearch := bfs.Init(corners[0])
	fromFirst := firstSearch.Distances(neighbors)
	second := corners[1]
	for _, corner := range corners[2:] {
		if fromFirst[corner] < fromFirst[second] {
			second = corner
		}
	}
	secondSearch := bfs.Init(second)
	fromSecond := secondSearch.Distances(neighbors)

	// In a square, only the center is one side-length from both adjacent corners.
	span := fromFirst[second]
	for id, distance := range fromFirst {
		if distance == span && fromSecond[id] == span {
			return id
		}
	}
	return 0
}

func part2(fileName string) int {
	return 0
}
