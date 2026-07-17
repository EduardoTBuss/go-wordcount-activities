package main

import "sort"

// wordCount pairs a word with its frequency to allow sorting (a map has no
// intrinsic order).
type wordCount struct {
	Word  string
	Count int
}

// topN returns the n most frequent words, sorted by decreasing count with an
// alphabetical tie-break. The tie-break is what makes the output
// deterministic: without it, words with the same count would appear in Go's
// random map iteration order.
func topN(freq map[string]int, n int) []wordCount {
	items := make([]wordCount, 0, len(freq))
	for w, c := range freq {
		items = append(items, wordCount{Word: w, Count: c})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Count != items[j].Count {
			return items[i].Count > items[j].Count // higher frequency first
		}
		return items[i].Word < items[j].Word // stable alphabetical tie-break
	})

	if n < 0 {
		n = 0
	}
	if n > len(items) {
		n = len(items)
	}
	return items[:n]
}
