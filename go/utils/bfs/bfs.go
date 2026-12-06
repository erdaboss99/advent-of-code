package bfs

import (
	"github.com/erdaboss99/advent-of-code-utils/queue"
)

type BFS[T comparable] struct {
	start   T
	queue   queue.Queue[T]
	visited map[T]bool
}

func Init[T comparable](start T) BFS[T] {
	q := queue.Init[T]()
	q.Push(start)

	return BFS[T]{
		start:   start,
		queue:   q,
		visited: map[T]bool{},
	}
}

func (b *BFS[T]) Loop() bool {
	return b.queue.HasItems()
}

func (b *BFS[T]) Pop() T {
	return b.queue.Pop()
}

func (b *BFS[T]) Push(item T) {
	b.queue.Push(item)
}

func (b *BFS[T]) IsVisited(item T) bool {
	return b.visited[item]
}

func (b *BFS[T]) VisitPoint(item T) {
	b.visited[item] = true
}

// Distances returns the shortest unweighted distance from start to each reachable node.
func (b *BFS[T]) Distances(neighbors func(T) []T) map[T]int {
	distances := map[T]int{b.start: 0}
	b.VisitPoint(b.start)
	for b.Loop() {
		current := b.Pop()
		for _, next := range neighbors(current) {
			if b.IsVisited(next) {
				continue
			}
			distances[next] = distances[current] + 1
			b.VisitPoint(next)
			b.Push(next)
		}
	}
	return distances
}
