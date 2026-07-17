package main

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const minLen = 3

// tokenize converts to lowercase, splits into words discarding any
// character that is not a letter (removes simple punctuation), and
// ignores words shorter than minLen characters. Length is counted in
// runes, not bytes, so accented words are measured correctly.
func tokenize(text string) []string {
	lower := strings.ToLower(text)
	fields := strings.FieldsFunc(lower, func(r rune) bool {
		return !unicode.IsLetter(r)
	})
	words := fields[:0]
	for _, w := range fields {
		if utf8.RuneCountInString(w) >= minLen {
			words = append(words, w)
		}
	}
	return words
}

// merge adds the counts from src into dst.
func merge(dst, src map[string]int) {
	for w, c := range src {
		dst[w] += c
	}
}

// equalMaps checks whether both maps contain exactly the same words
// with the same frequencies.
func equalMaps(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for w, c := range a {
		if b[w] != c {
			return false
		}
	}
	return true
}
