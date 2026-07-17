package main

import "testing"

func TestTokenize(t *testing.T) {
	got := tokenize("Hello, WORLD! a an the of it... Don't")
	want := []string{"hello", "world", "the", "don"}
	if len(got) != len(want) {
		t.Fatalf("length: got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}

func TestSequentialCounts(t *testing.T) {
	c := countSequential("the cat the dog the cat")
	if c["the"] != 3 || c["cat"] != 2 || c["dog"] != 1 {
		t.Fatalf("wrong counts: %v", c)
	}
}

func TestSeqEqualsConcurrent(t *testing.T) {
	text := "the quick brown fox the lazy dog the fox runs\n" +
		"brown brown fox dog cat cat cat the the the end\n" +
		"alpha beta gamma alpha beta alpha\n"
	seq := countSequential(text)
	for _, w := range []int{1, 2, 3, 4, 8, 16} {
		con := countConcurrent(text, w)
		if !equalMaps(seq, con) {
			t.Fatalf("workers=%d diverged", w)
		}
	}
}
