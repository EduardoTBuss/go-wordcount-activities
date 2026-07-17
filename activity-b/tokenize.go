package main

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// minWordRunes is the minimum length, in Unicode runes (not bytes), for a
// word to be counted. Using runes matters for accented words: "só" has 3
// bytes but only 2 runes, so it is correctly ignored.
const minWordRunes = 3

// isSeparator reports whether r separates words. Anything that is not a
// letter is a separator, which removes punctuation and digits while
// preserving accents (a letter such as 'ç' or 'ã' satisfies
// unicode.IsLetter).
func isSeparator(r rune) bool {
	return !unicode.IsLetter(r)
}

// tokenizeLine turns a line of text into its normalized words: splits on any
// non-letter rune, converts to lowercase, and filters by the minimum length
// in runes. It is the single source of truth about "what a word is" — both
// the sequential and the concurrent versions call it, so they can never
// diverge.
func tokenizeLine(line string) []string {
	fields := strings.FieldsFunc(line, isSeparator)
	words := make([]string, 0, len(fields))
	for _, f := range fields {
		w := strings.ToLower(f)
		if utf8.RuneCountInString(w) < minWordRunes {
			continue
		}
		words = append(words, w)
	}
	return words
}

// countInto increments dst for each word. It operates on a plain map, with
// no synchronization, so it is safe to reuse inside each worker's local map
// in the concurrent version.
func countInto(dst map[string]int, words []string) {
	for _, w := range words {
		dst[w]++
	}
}
