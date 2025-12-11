package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/erdaboss99/advent-of-code-utils/files"
	"github.com/erdaboss99/advent-of-code-utils/graph"
)

func main() {
	start := time.Now()
	result1 := part1("input.txt")
	fmt.Printf("Part 1: %d (%v)\n", result1, time.Since(start))

	start = time.Now()
	result2 := part2("input.txt")
	fmt.Printf("Part 2: %d (%v)\n", result2, time.Since(start))
}

func part1(fileName string) int {
	devices := getDevices(fileName)

	return graph.CountPaths(devices, "you", "out")
}

func part2(fileName string) int {
	devices := getDevices(fileName)

	return pathsThrough(devices, "svr", "dac", "fft", "out") +
		pathsThrough(devices, "svr", "fft", "dac", "out")
}

// The graph is acyclic, so every path visiting both devices meets them in one
// fixed order: chain the path counts of each leg for both possible orders.
func pathsThrough(devices map[string][]string, stops ...string) int {
	total := 1
	for i := 0; i+1 < len(stops) && total > 0; i++ {
		total *= graph.CountPaths(devices, stops[i], stops[i+1])
	}

	return total
}

func getDevices(fileName string) map[string][]string {
	devices := map[string][]string{}

	for _, line := range files.ReadLines(fileName) {
		name, outputs, _ := strings.Cut(line, ": ")
		devices[name] = strings.Fields(outputs)
	}

	return devices
}
