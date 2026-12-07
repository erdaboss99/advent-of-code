package math

import (
	"cmp"
	"maps"
	"math/big"
	"slices"
)

type LinearEquation[T cmp.Ordered] struct {
	Coefficients map[T]int
	Constant     int
}

type augmentedMatrix struct {
	rows [][]big.Int
	rhs  int
}

// GaussianElimination solves for a single target using an exact augmented matrix.
type GaussianElimination struct {
	matrix augmentedMatrix
}

func NewGaussianElimination[T cmp.Ordered](equations []LinearEquation[T], target T) GaussianElimination {
	return GaussianElimination{matrix: buildAugmentedMatrix(equations, target)}
}

// Solve reduces the matrix in place and returns the target's value if the
// system is consistent and determines a unique integer value for it.
func (g *GaussianElimination) Solve() (*big.Int, bool) {
	rhs := g.matrix.rhs
	targetCol := rhs - 1
	rank, lastPivot := g.matrix.eliminateBelowPivots()
	if rank == 0 || lastPivot != targetCol {
		return nil, false
	}
	for _, remaining := range g.matrix.rows[rank:] {
		if remaining[rhs].Sign() != 0 {
			return nil, false
		}
	}
	targetRow := g.matrix.rows[rank-1]
	value, remainder := new(big.Int).QuoRem(&targetRow[rhs], &targetRow[targetCol], new(big.Int))
	if remainder.Sign() != 0 {
		return nil, false
	}
	return value, true
}

func buildAugmentedMatrix[T cmp.Ordered](equations []LinearEquation[T], target T) augmentedMatrix {
	columns := map[T]int{}
	for _, equation := range equations {
		for name := range equation.Coefficients {
			if name != target {
				columns[name] = 0
			}
		}
	}
	for col, name := range slices.Sorted(maps.Keys(columns)) {
		columns[name] = col
	}
	// Put the target last so its pivot row gives its value directly.
	targetCol := len(columns)
	columns[target] = targetCol
	rhs := targetCol + 1
	matrix := make([][]big.Int, len(equations))
	for i, equation := range equations {
		matrix[i] = make([]big.Int, rhs+1)
		for name, coefficient := range equation.Coefficients {
			matrix[i][columns[name]].SetInt64(int64(coefficient))
		}
		matrix[i][rhs].SetInt64(int64(equation.Constant))
	}
	return augmentedMatrix{rows: matrix, rhs: rhs}
}

func (m *augmentedMatrix) eliminateBelowPivots() (rank, lastPivot int) {
	matrix, rhs := m.rows, m.rhs
	row, lastPivot := 0, -1
	divisor, pivotScale, lowerScale, term := new(big.Int), new(big.Int), new(big.Int), new(big.Int)
	for col := 0; col < rhs && row < len(matrix); col++ {
		pivot := row
		for pivot < len(matrix) && matrix[pivot][col].Sign() == 0 {
			pivot++
		}
		if pivot == len(matrix) {
			continue
		}
		matrix[row], matrix[pivot] = matrix[pivot], matrix[row]
		for _, lower := range matrix[row+1:] {
			if lower[col].Sign() == 0 {
				continue
			}
			// Cross-multiply by reduced coefficients to cancel this column without fractions.
			divisor.GCD(nil, nil, &matrix[row][col], &lower[col])
			lowerScale.Quo(&matrix[row][col], divisor)
			pivotScale.Quo(&lower[col], divisor)
			lower[col].SetInt64(0)
			for j := col + 1; j <= rhs; j++ {
				lower[j].Mul(&lower[j], lowerScale)
				if matrix[row][j].Sign() != 0 {
					lower[j].Sub(&lower[j], term.Mul(pivotScale, &matrix[row][j]))
				}
			}
		}
		lastPivot = col
		row++
	}
	return row, lastPivot
}
