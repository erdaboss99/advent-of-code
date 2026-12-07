package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/erdaboss99/advent-of-code-utils/conversion"
	"github.com/erdaboss99/advent-of-code-utils/files"
	"github.com/erdaboss99/advent-of-code-utils/math"
	"github.com/erdaboss99/advent-of-code-utils/points"
)

type resolver struct {
	instructions map[string]locationInstruction
	resolved     map[string]points.Point2
}

type locationInstruction struct {
	name, first, second string
	coords              points.Point2
}

func main() {
	start := time.Now()
	result1 := part1("input.txt")
	fmt.Printf("Part 1: %d,%d (%v)\n", result1.X, result1.Y, time.Since(start))

	start = time.Now()
	result2 := part2("input.txt")
	fmt.Printf("Part 2: %d,%d (%v)\n", result2.X, result2.Y, time.Since(start))
}

func part1(fileName string) points.Point2 {
	r := newResolver(readInstructions(fileName))
	return r.resolve("SHOVEL")
}

func part2(fileName string) points.Point2 {
	xEquations, yEquations := locationEquations(readInstructions(fileName))
	x, hasX := solveCoordinate(xEquations, "X")
	y, hasY := solveCoordinate(yEquations, "X")
	if !hasX || !hasY {
		return points.Point2{}
	}
	return points.Point2{X: x, Y: y}
}

func readInstructions(fileName string) []locationInstruction {
	lines := files.ReadLines(fileName)
	instructions := make([]locationInstruction, 0, len(lines))
	for _, line := range lines {
		name, rule, _ := strings.Cut(line, " is ")
		instruction := locationInstruction{name: name}
		if coords, ok := strings.CutPrefix(rule, "at "); ok {
			instruction.coords = parsePoint(coords)
		} else if pair, ok := strings.CutPrefix(rule, "between "); ok {
			instruction.first, instruction.second, _ = strings.Cut(pair, " and ")
		} else if coords, base, ok := strings.Cut(rule, " from "); ok {
			instruction.first = base
			instruction.coords = parsePoint(coords)
		} else {
			continue
		}
		instructions = append(instructions, instruction)
	}
	return instructions
}

func parsePoint(coords string) points.Point2 {
	xy := conversion.IntsFromString(coords, ",")
	return points.Point2{X: xy[0], Y: xy[1]}
}

func newResolver(instructions []locationInstruction) resolver {
	byName := make(map[string]locationInstruction, len(instructions))
	for _, instruction := range instructions {
		byName[instruction.name] = instruction
	}
	return resolver{instructions: byName, resolved: map[string]points.Point2{}}
}

func (r *resolver) resolve(name string) points.Point2 {
	if position, ok := r.resolved[name]; ok {
		return position
	}

	position := r.instructions[name].position(r.resolve)
	r.resolved[name] = position
	return position
}

func (i locationInstruction) position(resolve func(string) points.Point2) points.Point2 {
	if i.first == "" {
		return i.coords
	}
	first := resolve(i.first)
	if i.second != "" {
		return first.Midpoint(resolve(i.second))
	}
	return first.Add(i.coords)
}

func locationEquations(instructions []locationInstruction) (x, y []math.LinearEquation[string]) {
	for _, i := range instructions {
		coefficients := map[string]int{i.name: 1}
		if i.first != "" {
			coefficients[i.first]--
		}
		if i.second != "" {
			coefficients[i.name]++
			coefficients[i.second]--
		}
		x = append(x, math.LinearEquation[string]{Coefficients: coefficients, Constant: i.coords.X})
		y = append(y, math.LinearEquation[string]{Coefficients: coefficients, Constant: i.coords.Y})
	}
	return x, y
}

func solveCoordinate(equations []math.LinearEquation[string], target string) (int, bool) {
	system := math.NewGaussianElimination(equations, target)
	value, ok := system.Solve()
	if !ok || !value.IsInt64() {
		return 0, false
	}
	n := value.Int64()
	return int(n), int64(int(n)) == n
}
