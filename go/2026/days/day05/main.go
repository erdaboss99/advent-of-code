package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/erdaboss99/advent-of-code-utils/conversion"
	"github.com/erdaboss99/advent-of-code-utils/files"
)

const maxPresses = 3

type button func(value int) int

func main() {
	start := time.Now()
	result1 := part1("input.txt")
	fmt.Printf("Part 1: %d (%v)\n", result1, time.Since(start))

	start = time.Now()
	result2 := part2("input.txt")
	fmt.Printf("Part 2: %d (%v)\n", result2, time.Since(start))
}

func part1(fileName string) int {
	buttons := parseButtons(files.Read(fileName))

	reached := map[int]bool{0: true}
	frontier := []int{0}
	for range maxPresses {
		next := []int{}
		for _, value := range frontier {
			for _, press := range buttons {
				result := press(value)
				if !reached[result] {
					reached[result] = true
					next = append(next, result)
				}
			}
		}
		frontier = next
	}

	total := 0
	for value := range reached {
		total += value
	}

	return total
}

func part2(fileName string) int {
	return 0
}

func parseButtons(input string) []button {
	buttons := []button{}
	for _, field := range strings.Fields(input) {
		buttons = append(buttons, parseButton(strings.Trim(field, "[]")))
	}

	return buttons
}

func parseButton(label string) button {
	switch {
	case label == "oct":
		return func(value int) int { return conversion.IntFromString(strconv.FormatInt(int64(value), 8)) }
	case label == "bksp":
		return func(value int) int { return value / 10 }
	case strings.HasPrefix(label, "*"):
		factor := conversion.IntFromString(label[1:])
		return func(value int) int { return value * factor }
	case strings.HasPrefix(label, "/"):
		divisor := conversion.IntFromString(label[1:])
		return func(value int) int { return value / divisor }
	case strings.Contains(label, "->"):
		from, to, _ := strings.Cut(label, "->")
		return func(value int) int {
			return conversion.IntFromString(strings.ReplaceAll(strconv.Itoa(value), from, to))
		}
	default:
		return func(value int) int {
			if value == 0 {
				return conversion.IntFromString(label)
			}
			return conversion.IntFromString(strconv.Itoa(value) + label)
		}
	}
}
