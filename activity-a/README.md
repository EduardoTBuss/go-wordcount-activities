# Concurrent Word Counter in Go

Word-frequency counting over a text file, with **two versions** (sequential
and concurrent) that produce exactly the same frequency map. The sequential
version serves as the reference to validate the concurrent one.

## How to run

```bash
# the dataset is already included in this folder; to re-download it:
# curl -L -o AChristmasCarol_CharlesDickens_English.txt \
#   https://raw.githubusercontent.com/FilipeLopesPires/LargeText-WordCount/main/datasets/AChristmasCarol_CharlesDickens/AChristmasCarol_CharlesDickens_English.txt

# run (workers = number of CPUs by default)
go run . AChristmasCarol_CharlesDickens_English.txt

# run setting the number of goroutines for the concurrent version
go run . AChristmasCarol_CharlesDickens_English.txt 4
```

Run the tests:

```bash
go test ./...

# with the data race detector (recommended for concurrent code)
go test -race ./...
```

## Word processing (identical in both versions)

The `tokenize` function (in `wordcount.go`) is shared by both versions:

1. converts the text to lowercase;
2. splits words discarding any character that is not a letter
   (this removes simple punctuation);
3. ignores words with fewer than 3 characters.

Since both versions use the **same** tokenization function and only the
summing of counts is done differently, the resulting maps are identical.

## Concurrent strategy

**Fan-out / fan-in with partial maps**:

- **Work splitting:** the text is broken into lines and the lines are divided
  into `workers` contiguous chunks of roughly equal size. Splitting by lines
  guarantees no word is cut at the boundary between two chunks (`\n` is
  already a separator in the tokenization, so tokenizing line by line yields
  exactly the same tokens as tokenizing the whole text).
- **Parallel processing:** each chunk is processed by a goroutine, which
  counts words into its **own local map**. Since each goroutine writes only
  to its own map, there is no concurrent access to a shared map and no
  `mutex` is needed in the counting loop (only a `sync.WaitGroup` to wait for
  all of them).
- **Combining partial results:** after all goroutines finish (`wg.Wait()`),
  the main goroutine sums the local maps into a final map (`merge`). The sum
  is associative and commutative, so the result does not depend on the
  combination order.

## Correctness verification

The `equalMaps` function compares the **complete map**, not just the Top 20:

- checks that both maps have the same number of words;
- checks that each word has the same frequency in both versions.

The program prints `Equal results: yes/no`. In addition, `wordcount_test.go` tests sequential × concurrent equality for
several worker counts (1, 2, 3, 4, 8, 16), and `go test -race` confirms the
absence of data races in the concurrent version.

## Time measurement

Each version is measured with `time.Now()` / `time.Since()` wrapping **only**
the call to the counting function (the measured section is commented in
`main.go`). File reading happens beforehand and stays outside the
measurement, so both timings measure exactly the same work (counting words)
in an equivalent way.

**Measurement limitation:** `main.go` performs a single measurement of each
version, always running the sequential one first and the concurrent one right
after. This single-shot measurement is order-sensitive: the function that
runs second benefits from an already "warmed up" cache and allocator and
tends to look faster, regardless of which one it is. A robust comparison
would require alternating the order and averaging several runs (see next
section).

## Observed result

On the *A Christmas Carol* dataset (~163 KB, 4307 distinct words) the two
maps are always identical (`Equal results: yes`), for any number of
workers.

As for timing, **concurrency brings no gain on this file**. Measuring fairly
(average of 10 alternated runs), the sequential version sits around ~3.7 ms
and the concurrent one with 4 workers around ~4.5 ms — that is, the
concurrent version is **slightly slower**. The reason is the small file size:
the fixed cost of splitting the text, spawning the goroutines, and merging
the partial maps outweighs the parallelism gain.

The single-shot measurement in `main.go` even *suggests* the opposite (the
concurrent version appears faster), but that is an execution-order artifact —
since it runs after the sequential one, it benefits from the warmed-up
cache/allocator. Reversing the order makes the sequential version look
faster instead. The honest conclusion is therefore: **for this dataset the
versions are equivalent, with a slight edge for the sequential one**; the
real benefit of concurrency would only appear on considerably larger files
(hundreds of MB / GB), where the counting work dominates the overhead.

## Difficulties encountered

- **Guaranteeing identical maps:** the key was using a single tokenization
  function and splitting the work by lines, avoiding words being cut at chunk
  boundaries.
- **Concurrent access to `map`:** Go maps are not safe for concurrent writes.
  Solved by giving each goroutine a local map and only merging at the end,
  instead of using a shared map with a lock. Confirmed with `go test -race`.
- **Measuring time honestly:** the first impression (single shot) pointed to
  the concurrent version as faster, but it was an execution-order effect.
  Only by alternating the order and averaging several runs did it become
  clear that, for a file of this size, concurrency does not pay for its
  overhead.

## Structure

| File | Responsibility |
|---|---|
| `wordcount.go` | tokenization, merge, and map comparison (shared) |
| `sequential.go` | sequential version |
| `concurrent.go` | concurrent version (goroutines + WaitGroup) |
| `main.go` | reading, time measurement, comparison, and Top 20 |
| `wordcount_test.go` | correctness tests and version-equality tests |
