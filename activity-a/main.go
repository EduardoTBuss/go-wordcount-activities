package main

import (
	"fmt"
	"os"
	"runtime"
	"sort"
	"strconv"
	"time"
)

type pair struct {
	word  string
	count int
}

// topN returns the N most frequent words (alphabetical tie-break).
func topN(counts map[string]int, n int) []pair {
	pairs := make([]pair, 0, len(counts))
	for w, c := range counts {
		pairs = append(pairs, pair{w, c})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].count != pairs[j].count {
			return pairs[i].count > pairs[j].count
		}
		return pairs[i].word < pairs[j].word
	})
	if n > len(pairs) {
		n = len(pairs)
	}
	return pairs[:n]
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run . <file.txt> [workers]")
		os.Exit(1)
	}

	path := os.Args[1]
	workers := runtime.NumCPU()
	if len(os.Args) >= 3 {
		if v, err := strconv.Atoi(os.Args[2]); err == nil && v > 0 {
			workers = v
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("error reading file: %v\n", err)
		os.Exit(1)
	}
	text := string(data)

	// --- measured section: sequential version ---
	startSeq := time.Now()
	seq := countSequential(text)
	seqTime := time.Since(startSeq)

	// --- measured section: concurrent version ---
	startCon := time.Now()
	con := countConcurrent(text, workers)
	conTime := time.Since(startCon)

	equal := equalMaps(seq, con)

	fmt.Printf("File: %s\n", path)
	fmt.Printf("Workers (concurrent): %d\n", workers)
	fmt.Printf("Distinct words: %d\n", len(seq))
	fmt.Printf("Sequential time: %v\n", seqTime)
	fmt.Printf("Concurrent time: %v\n", conTime)
	if equal {
		fmt.Println("Equal results: yes")
	} else {
		fmt.Println("Equal results: no")
	}

	fmt.Println("\nTop 20 words:")
	for i, p := range topN(seq, 20) {
		fmt.Printf("%2d. %-15s %d\n", i+1, p.word, p.count)
	}
}
