package testutils

import (
	"sort"
	"strconv"
	"strings"
	"testing"
)

type Case struct {
	Num      int
	Expected int
}

// ExpandCases turns keys like "01-04" (inclusive range) or "09" (single
// case) into one Case per test input number, sorted for stable run order.
func ExpandCases(t *testing.T, cases map[string]int) []Case {
	t.Helper()
	out := []Case{}
	for key, expected := range cases {
		from, to, isRange := strings.Cut(key, "-")
		start, err := strconv.Atoi(from)
		if err != nil {
			t.Fatalf("invalid test case key %q: %v", key, err)
		}
		end := start
		if isRange {
			if end, err = strconv.Atoi(to); err != nil {
				t.Fatalf("invalid test case key %q: %v", key, err)
			}
		}
		for n := start; n <= end; n++ {
			out = append(out, Case{Num: n, Expected: expected})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Num < out[j].Num })
	return out
}
