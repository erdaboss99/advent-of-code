package graph

// CountPaths returns the number of distinct paths from `from` to `to` in a
// directed acyclic graph given as an adjacency map. Results are memoized per
// node, so each node is expanded only once.
func CountPaths[T comparable](adjacency map[T][]T, from, to T) int {
	cache := map[T]int{}

	var count func(node T) int
	count = func(node T) int {
		if node == to {
			return 1
		}
		if cached, ok := cache[node]; ok {
			return cached
		}

		total := 0
		for _, next := range adjacency[node] {
			total += count(next)
		}

		cache[node] = total
		return total
	}

	return count(from)
}
