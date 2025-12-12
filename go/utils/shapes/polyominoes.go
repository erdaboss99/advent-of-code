package shapes

import (
	"slices"

	"github.com/erdaboss99/advent-of-code-utils/points"
)

// Polyomino is a set of grid cells, kept normalized: the smallest X and Y are
// zero and the cells are sorted in reading order (by Y, then X).
type Polyomino struct {
	Cells []points.Point2
}

// newPolyomino builds a normalized polyomino from arbitrary cells.
func newPolyomino(cells []points.Point2) Polyomino {
	if len(cells) == 0 {
		return Polyomino{}
	}

	minX, minY := cells[0].X, cells[0].Y
	for _, c := range cells {
		minX, minY = min(minX, c.X), min(minY, c.Y)
	}

	normalized := make([]points.Point2, len(cells))
	for i, c := range cells {
		normalized[i] = points.Point2{X: c.X - minX, Y: c.Y - minY}
	}

	slices.SortFunc(normalized, func(a, b points.Point2) int {
		if a.Y != b.Y {
			return a.Y - b.Y
		}
		return a.X - b.X
	})

	return Polyomino{Cells: normalized}
}

// PolyominoFromPattern collects the cells of lines that hold the on byte.
func PolyominoFromPattern(lines []string, on byte) Polyomino {
	cells := []points.Point2{}

	for y, line := range lines {
		for x := range len(line) {
			if line[x] == on {
				cells = append(cells, points.Point2{X: x, Y: y})
			}
		}
	}

	return newPolyomino(cells)
}

// Size is the number of cells.
func (p Polyomino) Size() int {
	return len(p.Cells)
}

// Orientations returns the distinct rotations and reflections (at most eight).
func (p Polyomino) Orientations() []Polyomino {
	orientations := []Polyomino{}

	current := slices.Clone(p.Cells)
	for flip := range 2 {
		for range 4 {
			orientation := newPolyomino(current)
			if !slices.ContainsFunc(orientations, func(o Polyomino) bool {
				return slices.Equal(o.Cells, orientation.Cells)
			}) {
				orientations = append(orientations, orientation)
			}

			// Quarter turn clockwise.
			for i, c := range current {
				current[i] = points.Point2{X: -c.Y, Y: c.X}
			}
		}

		if flip == 0 {
			// Mirror horizontally.
			for i, c := range current {
				current[i] = points.Point2{X: -c.X, Y: c.Y}
			}
		}
	}

	return orientations
}
