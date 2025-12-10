package conversion

import (
	"strconv"
	"strings"
)

func IntFromString(str string) int {
	val, err := strconv.Atoi(str)
	if err != nil {
		panic(err)
	}

	return val
}

// IntsFromString splits str on sep and converts every part to an int.
func IntsFromString(str string, sep string) []int {
	parts := strings.Split(str, sep)
	vals := make([]int, len(parts))

	for i, part := range parts {
		vals[i] = IntFromString(part)
	}

	return vals
}
