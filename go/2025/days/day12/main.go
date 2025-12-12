package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/erdaboss99/advent-of-code-utils/conversion"
	"github.com/erdaboss99/advent-of-code-utils/files"
	"github.com/erdaboss99/advent-of-code-utils/math"
	"github.com/erdaboss99/advent-of-code-utils/shapes"
)

type Present struct {
	Size         int
	Orientations []shapes.Polyomino
}

type Region struct {
	Width, Height int
	Counts        []int
}

func main() {
	start := time.Now()
	result1 := part1("input.txt")
	fmt.Printf("Part 1: %d (%v)\n", result1, time.Since(start))
}

func part1(fileName string) int {
	presents, regions := getSummary(fileName)

	fitting := 0
	for _, region := range regions {
		if canFit(presents, region) {
			fitting++
		}
	}

	return fitting
}

func canFit(presents []Present, region Region) bool {
	area := region.Width * region.Height

	cells, count := 0, math.Sum(region.Counts)
	for i, c := range region.Counts {
		cells += c * presents[i].Size
	}

	if cells > area {
		return false
	}

	// Every present fits in a 3x3 box, so a grid of disjoint boxes always works.
	if (region.Width/3)*(region.Height/3) >= count {
		return true
	}

	occupied := make([]bool, area)
	counts := append([]int(nil), region.Counts...)

	return place(presents, region.Width, region.Height, occupied, counts, 0, area-cells)
}

// place walks the cells in reading order: the first free cell is either left
// empty (spending the slack) or becomes the first cell of some present.
func place(
	presents []Present,
	width, height int,
	occupied []bool,
	counts []int,
	pos, slack int,
) bool {
	for pos < len(occupied) && occupied[pos] {
		pos++
	}

	remaining := false
	for _, c := range counts {
		remaining = remaining || c > 0
	}
	if !remaining {
		return true
	}
	if pos == len(occupied) {
		return false
	}

	x, y := pos%width, pos/width

	for i, present := range presents {
		if counts[i] == 0 {
			continue
		}

		for _, orientation := range present.Orientations {
			anchor := orientation.Cells[0]
			targets := make([]int, 0, orientation.Size())

			for _, c := range orientation.Cells {
				tx, ty := x+c.X-anchor.X, y+c.Y-anchor.Y
				if tx < 0 || tx >= width || ty >= height || occupied[ty*width+tx] {
					break
				}
				targets = append(targets, ty*width+tx)
			}
			if len(targets) < orientation.Size() {
				continue
			}

			for _, t := range targets {
				occupied[t] = true
			}
			counts[i]--

			if place(presents, width, height, occupied, counts, pos+1, slack) {
				return true
			}

			counts[i]++
			for _, t := range targets {
				occupied[t] = false
			}
		}
	}

	if slack == 0 {
		return false
	}

	occupied[pos] = true
	fits := place(presents, width, height, occupied, counts, pos+1, slack-1)
	occupied[pos] = false

	return fits
}

func getSummary(fileName string) ([]Present, []Region) {
	sections := files.ReadSections(fileName)

	presents := []Present{}
	for _, section := range sections[:len(sections)-1] {
		shape := shapes.PolyominoFromPattern(section[1:], '#')
		presents = append(presents, Present{
			Size:         shape.Size(),
			Orientations: shape.Orientations(),
		})
	}

	regions := []Region{}
	for _, line := range sections[len(sections)-1] {
		size, counts, _ := strings.Cut(line, ": ")
		dims := conversion.IntsFromString(size, "x")
		regions = append(regions, Region{
			Width:  dims[0],
			Height: dims[1],
			Counts: conversion.IntsFromString(counts, " "),
		})
	}

	return presents, regions
}
