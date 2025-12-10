package main

import (
	"fmt"
	"math/bits"
	"strings"
	"time"

	"github.com/erdaboss99/advent-of-code-utils/conversion"
	"github.com/erdaboss99/advent-of-code-utils/files"
)

type Machine struct {
	Target  uint
	Buttons []uint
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
	return 0
}

// Pressing a button twice cancels out, so each button is pressed at most once.
// Try every subset of buttons and keep the smallest one producing the target.
func fewestPresses(machine Machine) int {
	best := len(machine.Buttons) + 1

	for subset := range 1 << len(machine.Buttons) {
		presses := bits.OnesCount(uint(subset))
		if presses >= best {
			continue
		}

		lights := uint(0)
		for i, button := range machine.Buttons {
			if subset&(1<<i) != 0 {
				lights ^= button
			}
		}

		if lights == machine.Target {
			best = presses
		}
	}

	return best
}

func getMachines(fileName string) (machines []Machine) {
	lines := files.ReadLines(fileName)
	for _, line := range lines {
		machine := Machine{}

		for field := range strings.FieldsSeq(line) {
			inner := field[1 : len(field)-1]

			switch field[0] {
			case '[':
				for i, c := range inner {
					if c == '#' {
						machine.Target |= 1 << i
					}
				}
			case '(':
				button := uint(0)
				for idx := range strings.SplitSeq(inner, ",") {
					button |= 1 << conversion.IntFromString(idx)
				}
				machine.Buttons = append(machine.Buttons, button)
			}
		}

		machines = append(machines, machine)
	}

	return machines
}
