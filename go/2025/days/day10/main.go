package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/erdaboss99/advent-of-code-utils/bitmask"
	"github.com/erdaboss99/advent-of-code-utils/conversion"
	"github.com/erdaboss99/advent-of-code-utils/files"
)

type Machine struct {
	Target   uint
	Buttons  []uint
	Joltages []int
}

type Combination struct {
	Presses int
	Effect  []int
}

func main() {
	start := time.Now()
	result1 := part1("input.txt")
	fmt.Printf("Part 1: %d (%v)\n", result1, time.Since(start))

	start = time.Now()
	result2 := part2("input.txt")
	fmt.Printf("Part 2: %d (%v)\n", result2, time.Since(start))
}

func part1(fileName string) int {
	machines := getMachines(fileName)

	total := 0
	for _, machine := range machines {
		total += fewestPresses(machine)
	}

	return total
}

func part2(fileName string) int {
	machines := getMachines(fileName)

	total := 0
	for _, machine := range machines {
		total += fewestJoltagePresses(machine)
	}

	return total
}

// Pressing a button twice cancels out, so each button is pressed at most once.
// Try every subset of buttons and keep the smallest one producing the target.
func fewestPresses(machine Machine) int {
	best := len(machine.Buttons) + 1

	for subset := range bitmask.Subsets(len(machine.Buttons)) {
		presses := bitmask.Count(subset)
		if presses >= best {
			continue
		}

		lights := uint(0)
		for i, button := range machine.Buttons {
			if bitmask.Has(subset, i) {
				lights ^= button
			}
		}

		if lights == machine.Target {
			best = presses
		}
	}

	return best
}

// The parity of each counter only depends on which buttons are pressed an odd
// number of times. For every subset of buttons pressed once whose parity matches
// the target, subtract its effect: the remainder is even, so it can be halved
// and solved recursively, with every press of that half counting twice.
func fewestJoltagePresses(machine Machine) int {
	combinationsByParity := map[uint][]Combination{}

	for subset := range bitmask.Subsets(len(machine.Buttons)) {
		effect := make([]int, len(machine.Joltages))
		parity := uint(0)

		for i, button := range machine.Buttons {
			if bitmask.Has(subset, i) {
				parity ^= button
				for j := range effect {
					if bitmask.Has(button, j) {
						effect[j]++
					}
				}
			}
		}

		combinationsByParity[parity] = append(combinationsByParity[parity], Combination{
			Presses: bitmask.Count(subset),
			Effect:  effect,
		})
	}

	const impossible = 1 << 30
	cache := map[string]int{}

	solve := func(target []int) int { return 0 }
	solve = func(target []int) int {
		key := fmt.Sprint(target)
		if cached, ok := cache[key]; ok {
			return cached
		}

		parity := uint(0)
		allZero := true
		for i, value := range target {
			if value != 0 {
				allZero = false
			}
			if value%2 == 1 {
				parity |= 1 << i
			}
		}
		if allZero {
			return 0
		}

		best := impossible
		for _, combination := range combinationsByParity[parity] {
			half := make([]int, len(target))
			valid := true

			for i := range target {
				remaining := target[i] - combination.Effect[i]
				if remaining < 0 {
					valid = false
					break
				}
				half[i] = remaining / 2
			}

			if !valid {
				continue
			}

			if presses := combination.Presses + 2*solve(half); presses < best {
				best = presses
			}
		}

		cache[key] = best
		return best
	}

	return solve(machine.Joltages)
}

func getMachines(fileName string) (machines []Machine) {
	lines := files.ReadLines(fileName)
	for _, line := range lines {
		machine := Machine{}

		for field := range strings.FieldsSeq(line) {
			inner := field[1 : len(field)-1]

			switch field[0] {
			case '[':
				machine.Target = bitmask.FromPattern(inner, '#')
			case '(':
				button := bitmask.FromIndices(conversion.IntsFromString(inner, ","))
				machine.Buttons = append(machine.Buttons, button)
			case '{':
				machine.Joltages = conversion.IntsFromString(inner, ",")
			}
		}

		machines = append(machines, machine)
	}

	return machines
}
