// Package wordcount implements word-frequency counting for a text,
// following the Activity C specification:
//
//   - convert words to lowercase;
//   - remove simple punctuation;
//   - ignore words shorter than 3 characters;
//   - count the frequency of each remaining word.
package wordcount

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// CountWords receives a text and returns a word → frequency map.
//
// Word splitting treats any character that is not a letter or a digit as a
// separator — this removes simple punctuation (comma, period, exclamation
// mark, question mark, semicolon, etc.) without destroying accented
// characters such as "á" or "ú".
//
// The short-word cutoff counts runes (actual characters), not bytes: in
// UTF-8, "útil" takes 5 bytes but has 4 characters, and a byte-based cutoff
// would misclassify accented words.
func CountWords(text string) map[string]int {
	counts := make(map[string]int)
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	for _, w := range words {
		if utf8.RuneCountInString(w) < 3 {
			continue
		}
		counts[w]++
	}
	return counts
}
