package main

import (
	"runtime"
	"strings"
	"sync"
)

// countConcurrentText counts word frequencies over text already in memory
// using the chosen strategy: split into lines, partition the lines across
// `workers` goroutines, each counting into ITS own local map (no shared
// mutable state), a WaitGroup to join, and a final reduction done by a
// single goroutine summing the partials. It must produce exactly the same
// map as countSequentialText.
func countConcurrentText(text string, workers int) map[string]int {
	if workers < 1 {
		workers = runtime.NumCPU()
	}

	lines := strings.Split(text, "\n")

	// Never create more workers than there are lines (avoids empty goroutines
	// and keeps the partition well-defined).
	if workers > len(lines) {
		workers = len(lines)
	}
	if workers < 1 {
		workers = 1
	}

	// One partial map per worker. Each goroutine writes ONLY to its own index,
	// so distinct indices of this slice are touched by distinct goroutines —
	// no overlap, no reallocation, hence no data race.
	partials := make([]map[string]int, workers)

	var wg sync.WaitGroup
	wg.Add(workers)

	// Contiguous, disjoint, and complete partition of the lines slice
	// (ceiling division).
	chunk := (len(lines) + workers - 1) / workers

	for w := 0; w < workers; w++ {
		lo := w * chunk
		hi := lo + chunk
		if lo > len(lines) {
			lo = len(lines)
		}
		if hi > len(lines) {
			hi = len(lines)
		}

		go func(idx, start, end int) {
			defer wg.Done()
			local := make(map[string]int)
			for _, line := range lines[start:end] {
				countInto(local, tokenizeLine(line))
			}
			partials[idx] = local // writes only to its own slot
		}(w, lo, hi)
	}

	wg.Wait() // happens-before barrier: all partials are ready past this point

	// Reduction by a single goroutine — no concurrency, hence no lock. The sum
	// is associative and commutative, so the merge order does not change the
	// result.
	final := make(map[string]int)
	for _, p := range partials {
		for word, c := range p {
			final[word] += c
		}
	}
	return final
}

// mapsEqual compares two frequency maps by CONTENT (every key and value),
// not by printed output — a Go map's iteration order is random, so comparing
// text would give false negatives. This is the equivalence check against the
// sequential oracle.
func mapsEqual(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if bv, ok := b[k]; !ok || bv != v {
			return false
		}
	}
	return true
}
