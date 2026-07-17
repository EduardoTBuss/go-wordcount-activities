package main

import (
	"os"
	"strings"
)

// countSequentialText counts word frequencies from text already in memory,
// with no I/O. Splitting on "\n" matches the concurrent version exactly (a
// line break never cuts a word), so both tokenize identically by
// construction. This is the timed function — file reading is deliberately
// kept off the clock.
func countSequentialText(text string) map[string]int {
	freq := make(map[string]int)
	for _, line := range strings.Split(text, "\n") {
		countInto(freq, tokenizeLine(line))
	}
	return freq
}

// CountSequential keeps the original signature so existing callers/tests
// remain valid: it reads the whole file into memory and delegates to
// countSequentialText.
func CountSequential(path string) (map[string]int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return countSequentialText(string(data)), nil
}
