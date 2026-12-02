package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1(t *testing.T) {
	t.Run("Part 1 - test input - 01", func(t *testing.T) {
		expected := 11
		actual := part1("test-input01-01.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("Part 1 - test input - 02", func(t *testing.T) {
		expected := 30
		actual := part1("test-input01-02.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("Part 1 - test input - 03", func(t *testing.T) {
		expected := 35
		actual := part1("test-input01-03.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("Part 1 - real input", func(t *testing.T) {
		expected := 3337
		actual := part1("input.txt")
		assert.Equal(t, expected, actual)
	})
}

func TestPart2(t *testing.T) {
	t.Run("Part 2 - test input - 01", func(t *testing.T) {
		expected := 33
		actual := part2("test-input02-01.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("Part 2 - test input - 02", func(t *testing.T) {
		expected := 55
		actual := part2("test-input02-02.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("Part 2 - test input - 03", func(t *testing.T) {
		expected := 103
		actual := part2("test-input02-03.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("Part 2 - real input", func(t *testing.T) {
		expected := 5539
		actual := part2("input.txt")
		assert.Equal(t, expected, actual)
	})
}
