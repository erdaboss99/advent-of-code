package main

import (
	"fmt"
	"testing"

	"github.com/erdaboss99/advent-of-code-utils/testutils"
	"github.com/stretchr/testify/assert"
)

func TestPart1(t *testing.T) {
	part1TestCases := map[string]int{
		"01-04": 1,
		"05-08": 2,
		"09":    5,
		"10":    30,
	}

	for _, tc := range testutils.ExpandCases(t, part1TestCases) {
		t.Run(fmt.Sprintf("Part 1 - test input - %02d", tc.Num), func(t *testing.T) {
			actual := part1(fmt.Sprintf("test-input01-%02d.txt", tc.Num))
			assert.Equal(t, tc.Expected, actual)
		})
	}

	t.Run("Part 1 - real input", func(t *testing.T) {
		expected := 327
		actual := part1("input.txt")
		assert.Equal(t, expected, actual)
	})
}

func TestPart2(t *testing.T) {
	part2TestCases := map[string]int{
		"01-04": 1,
		"05-06": 6,
		"07":    5,
		"08":    196,
	}

	for _, tc := range testutils.ExpandCases(t, part2TestCases) {
		t.Run(fmt.Sprintf("Part 2 - test input - %02d", tc.Num), func(t *testing.T) {
			actual := part2(fmt.Sprintf("test-input02-%02d.txt", tc.Num))
			assert.Equal(t, tc.Expected, actual)
		})
	}

	t.Run("Part 2 - real input", func(t *testing.T) {
		expected := 1242
		actual := part2("input.txt")
		assert.Equal(t, expected, actual)
	})
}
