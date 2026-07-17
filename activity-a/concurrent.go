package main

import (
	"strings"
	"sync"
)

// countConcurrent splits the text into lines, distributes chunks of lines
// across `workers` goroutines (each with its own local map), and combines
// the partial results into a final map.
func countConcurrent(text string, workers int) map[string]int {
	if workers < 1 {
		workers = 1
	}

	lines := strings.Split(text, "\n")
	if workers > len(lines) {
		workers = len(lines)
	}
	if workers < 1 {
		workers = 1
	}

	chunkSize := (len(lines) + workers - 1) / workers
	partials := make([]map[string]int, workers)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if end > len(lines) {
			end = len(lines)
		}
		wg.Add(1)
		go func(idx, start, end int) {
			defer wg.Done()
			local := make(map[string]int)
			for _, line := range lines[start:end] {
				for _, w := range tokenize(line) {
					local[w]++
				}
			}
			partials[idx] = local
		}(i, start, end)
	}
	wg.Wait()

	final := make(map[string]int)
	for _, p := range partials {
		merge(final, p)
	}
	return final
}
