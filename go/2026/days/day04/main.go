package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/erdaboss99/advent-of-code-utils/files"
)

const unknown = '?'

func main() {
	start := time.Now()
	result1 := part1("input.txt")
	fmt.Printf("Part 1: %d (%v)\n", result1, time.Since(start))

	start = time.Now()
	result2 := part2("input.txt")
	fmt.Printf("Part 2: %d (%v)\n", result2, time.Since(start))
}

func part1(fileName string) int {
	total := 0
	for _, barcode := range files.ReadLines(fileName) {
		total += shortestPeriod(barcode)
	}

	return total
}

func part2(fileName string) int {
	return shortestPeriod(strings.Join(files.ReadLines(fileName), ""))
}

// shortestPeriod returns the fewest instructions whose repetition reproduces
// every known color of the barcode. Wildcards make periods non-monotonic (a
// period can fail while a longer non-multiple succeeds), so every length is
// tried in order.
func shortestPeriod(barcode string) int {
	for period := 1; period < len(barcode); period++ {
		if fitsPeriod(barcode, period) {
			return period
		}
	}

	return len(barcode)
}

// fitsPeriod reports whether all known colors at positions congruent modulo
// period agree with each other.
func fitsPeriod(barcode string, period int) bool {
	for offset := range period {
		color := byte(unknown)
		for i := offset; i < len(barcode); i += period {
			if barcode[i] == unknown {
				continue
			}
			if color == unknown {
				color = barcode[i]
			} else if barcode[i] != color {
				return false
			}
		}
	}

	return true
}
