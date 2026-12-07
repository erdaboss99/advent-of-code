package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/erdaboss99/advent-of-code-utils/conversion"
	"github.com/erdaboss99/advent-of-code-utils/files"
	"github.com/erdaboss99/advent-of-code-utils/points"
)

type resolver struct {
	resolve  func(name string) points.Point2
	resolved map[string]points.Point2
}

func main() {
	start := time.Now()
	result1 := part1("input.txt")
	fmt.Printf("Part 1: %d,%d (%v)\n", result1.X, result1.Y, time.Since(start))

	start = time.Now()
	result2 := part2("input.txt")
	fmt.Printf("Part 2: %d (%v)\n", result2, time.Since(start))
}

func part1(fileName string) points.Point2 {
	instructions := map[string]string{}
	for _, line := range files.ReadLines(fileName) {
		name, instruction, _ := strings.Cut(line, " is ")
		instructions[name] = instruction
	}

	r := resolver{resolved: map[string]points.Point2{}}
	r.resolve = func(name string) points.Point2 {
		if position, ok := r.resolved[name]; ok {
			return position
		}

		instruction := instructions[name]
		position := points.Point2{}
		if coords, ok := strings.CutPrefix(instruction, "at "); ok {
			xy := conversion.IntsFromString(coords, ",")
			position = points.Point2{X: xy[0], Y: xy[1]}
		} else if pair, ok := strings.CutPrefix(instruction, "between "); ok {
			first, second, _ := strings.Cut(pair, " and ")
			position = r.resolve(first).Midpoint(r.resolve(second))
		} else if coords, base, ok := strings.Cut(instruction, " from "); ok {
			xy := conversion.IntsFromString(coords, ",")
			origin := r.resolve(base)
			position = origin.Add(points.Point2{X: xy[0], Y: xy[1]})
		}
		r.resolved[name] = position
		return position
	}

	return r.resolve("SHOVEL")
}

func part2(fileName string) int {
	return 0
}
