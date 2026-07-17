package main

// countSequential counts word frequencies without concurrency.
func countSequential(text string) map[string]int {
	counts := make(map[string]int)
	for _, w := range tokenize(text) {
		counts[w]++
	}
	return counts
}
