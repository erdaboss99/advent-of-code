package main

import (
	"testing"

	"github.com/erdaboss99/advent-of-code-utils/points"
	"github.com/stretchr/testify/assert"
)

func TestPart1(t *testing.T) {
	t.Run("Part 1 - test input", func(t *testing.T) {
		expected := points.Point2{X: 10185, Y: 13797}
		actual := part1("test-input.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("Part 1 - real input", func(t *testing.T) {
		expected := points.Point2{X: 16570, Y: 19483}
		actual := part1("input.txt")
		assert.Equal(t, expected, actual)
	})
}

func TestPart2(t *testing.T) {
	t.Run("Part 2 - test input", func(t *testing.T) {
		expected := points.Point2{X: 8, Y: 7}
		actual := part2("test-input-part2.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("Part 2 - real input", func(t *testing.T) {
		expected := points.Point2{X: 19764, Y: 17662}
		actual := part2("input.txt")
		assert.Equal(t, expected, actual)
	})
}
