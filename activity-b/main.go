package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run . <file.txt> [workers]")
		os.Exit(2)
	}
	path := os.Args[1]

	workers := 0 // 0 => countConcurrentText uses runtime.NumCPU()
	if len(os.Args) >= 3 {
		n, err := strconv.Atoi(os.Args[2])
		if err != nil || n < 1 {
			fmt.Fprintf(os.Stderr, "error: invalid number of workers: %q\n", os.Args[2])
			os.Exit(2)
		}
		workers = n
	}

	// Read the file ONCE, before timing, so the clock measures only the counting.
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	text := string(data)

	startSeq := time.Now()
	seq := countSequentialText(text)
	seqElapsed := time.Since(startSeq)

	startCon := time.Now()
	con := countConcurrentText(text, workers)
	conElapsed := time.Since(startCon)

	equalStr := "yes"
	if !mapsEqual(seq, con) {
		equalStr = "no"
		fmt.Fprintln(os.Stderr, "DIVERGENCE seq vs con:")
		fmt.Fprintln(os.Stderr, formatDiff(diffMaps(seq, con), 20))
	}

	fmt.Printf("Sequential time:  %v\n", seqElapsed)
	fmt.Printf("Concurrent time:  %v\n", conElapsed)
	if conElapsed > 0 {
		fmt.Printf("Speedup:          %.2fx\n", float64(seqElapsed)/float64(conElapsed))
	}
	fmt.Printf("Equal results:    %s\n", equalStr)
	fmt.Printf("Distinct words:   %d\n\n", len(seq))

	fmt.Println("Top 20 words:")
	for i, wc := range topN(seq, 20) {
		fmt.Printf("%2d. %-20s %d\n", i+1, wc.Word, wc.Count)
	}
}
