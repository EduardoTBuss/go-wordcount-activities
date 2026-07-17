package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// canonicalContent mirrors small_test.txt exactly (the assignment's example,
// in Portuguese). Kept as a Go string so the test is hermetic and stable in
// encoding (UTF-8 NFC), regardless of how the file was saved on disk.
const canonicalContent = "Casa, casa! A casa é azul.\n" +
	"Árvore; árvore? verde.\n" +
	"Go go Go. IA é útil, mas IA erra.\n"

// expectedCounts is the expected frequency map after applying the rules:
// lowercase, split on any non-letter, discard words with < 3 runes.
func expectedCounts() map[string]int {
	return map[string]int{
		"casa":   3,
		"árvore": 2,
		"azul":   1,
		"verde":  1,
		"útil":   1,
		"mas":    1,
		"erra":   1,
	}
}

// assertCounts fails with a clear, per-key message on any divergence:
// missing key, wrong value, or unexpected extra key.
func assertCounts(t *testing.T, got, want map[string]int) {
	t.Helper()
	for k, wv := range want {
		gv, ok := got[k]
		if !ok {
			t.Errorf("missing key %q: want %d, got (missing)", k, wv)
			continue
		}
		if gv != wv {
			t.Errorf("key %q: want %d, got %d", k, wv, gv)
		}
	}
	for k, gv := range got {
		if _, ok := want[k]; !ok {
			t.Errorf("unexpected extra key %q with count %d", k, gv)
		}
	}
}

func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write %s: %v", name, err)
	}
	return path
}

// Golden case: the assignment's canonical example.
func TestCountSequential_Canonical(t *testing.T) {
	path := writeTemp(t, "small_test.txt", canonicalContent)

	got, err := CountSequential(path)
	if err != nil {
		t.Fatalf("CountSequential returned error: %v", err)
	}
	assertCounts(t, got, expectedCounts())
}

// Error path: a missing file must return an error, not an empty map.
func TestCountSequential_MissingFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does_not_exist.txt")
	if _, err := CountSequential(missing); err == nil {
		t.Fatal("want error for missing file, got nil")
	}
}

// Edge: an empty file produces an empty map and no error.
func TestCountSequential_EmptyFile(t *testing.T) {
	path := writeTemp(t, "empty.txt", "")

	got, err := CountSequential(path)
	if err != nil {
		t.Fatalf("CountSequential returned error on empty file: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("want empty map for empty file, got %v", got)
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) { // nil and empty slice are treated as equal
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Sequential × concurrent equivalence: the concurrent version must produce
// exactly the same map as the sequential oracle, for several worker counts
// (including more workers than lines). Run with `go test -race` to exercise
// the race detector over countConcurrentText.
func TestConcurrentMatchesSequential(t *testing.T) {
	texts := map[string]string{
		"canonical":   canonicalContent,
		"empty":       "",
		"single_line": "casa casa azul árvore árvore verde",
		"with_crlf":   "Casa, casa!\r\nAzul azul azul.\r\n",
		"many_lines":  strings.Repeat("the quick brown fox jumps over the lazy dog\n", 500),
	}
	for name, text := range texts {
		for _, workers := range []int{1, 2, 4, 8, 100} {
			t.Run(name+"/w"+strconv.Itoa(workers), func(t *testing.T) {
				seq := countSequentialText(text)
				con := countConcurrentText(text, workers)
				if !mapsEqual(seq, con) {
					t.Errorf("divergence with %d workers: seq=%v con=%v", workers, seq, con)
				}
			})
		}
	}
}

// Unit test of the pure tokenizer: case, punctuation/digit/hyphen as
// separators, accent preservation, and the < 3 runes filter.
func TestTokenizeLine(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"case folding", "Casa CASA CaSa", []string{"casa", "casa", "casa"}},
		{"punctuation separates", "casa, casa! azul.", []string{"casa", "casa", "azul"}},
		{"discards shorter than 3 runes", "A é go ia casa", []string{"casa"}},
		{"accents preserved and lowercased", "Árvore ÚTIL", []string{"árvore", "útil"}},
		{"digits and hyphens separate", "casa-azul 12verde34", []string{"casa", "azul", "verde"}},
		{"exactly 3 runes kept", "mas sol céu", []string{"mas", "sol", "céu"}},
		{"empty line yields nothing", "", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tokenizeLine(tc.in)
			if !equalStrings(got, tc.want) {
				t.Errorf("tokenizeLine(%q) = %v; want %v", tc.in, got, tc.want)
			}
		})
	}
}
