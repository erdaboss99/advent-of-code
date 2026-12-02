package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/erdaboss99/advent-of-code-utils/files"
	"github.com/erdaboss99/advent-of-code-utils/math"
)

const colors = "roygbv"

func main() {
	start := time.Now()
	result1 := part1("input.txt")
	fmt.Printf("Part 1: %d (%v)\n", result1, time.Since(start))

	start = time.Now()
	result2 := part2("input.txt")
	fmt.Printf("Part 2: %d (%v)\n", result2, time.Since(start))
}

func part1(fileName string) int {
	return travelDistance(parseProgram(fileName))
}

func part2(fileName string) int {
	return 0
}

// travelDistance returns the total distance the robot travels from a red
// waypoint, always moving to the next waypoint of the instructed color.
func travelDistance(program []int) int {
	position, distance := 0, 0

	for _, target := range program {
		step := math.Mod(target-position-1, len(colors)) + 1
		distance += step
		position = target
	}

	return distance
}

func parseProgram(fileName string) []int {
	line := strings.TrimSpace(files.ReadLines(fileName)[0])
	program := make([]int, len(line))

	for i, char := range line {
		program[i] = strings.IndexRune(colors, char)
	}

	return program
}
