package main

import (
	"testing"

	"github.com/erdaboss99/advent-of-code-utils/points"
	"github.com/stretchr/testify/assert"
)

func TestPart1(t *testing.T) {
	t.Run("Part 1 - test input", func(t *testing.T) {
		expected := 6
		actual := part1("test-input.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("Part 1 - real input", func(t *testing.T) {
		expected := 700
		actual := part1("input.txt")
		assert.Equal(t, expected, actual)
	})
}

func TestPart2(t *testing.T) {
	t.Run("Part 2 - test input", func(t *testing.T) {
		anchors := [3]points.Point2{{X: 11, Y: 20}, {X: 10, Y: 22}, {X: 12, Y: 20}}
		expected := points.Point2{X: 12, Y: 22}
		actual := part2("test-input.txt", anchors, 7)
		assert.Equal(t, expected, actual)
	})

	t.Run("Part 2 - real input", func(t *testing.T) {
		expected := points.Point2{X: 34, Y: 50}
		actual := part2("input.txt", realAnchors, realTarget)
		assert.Equal(t, expected, actual)
	})
}
