# Concurrent Word-Frequency Counter (Go)

Counts the word frequencies of a `.txt` file and prints the 20 most frequent
ones. It exists to compare, in practice, a **sequential** and a **concurrent**
version that must produce **exactly the same** frequency map — and to measure
whether (and when) concurrency actually pays off. The short answer, given
honestly up front: it only pays off above a certain file size; on small files,
the overhead swallows the gain.

> How this activity was conducted (human + AI arrangement) is described in
> [`META_PROCESS.md`](META_PROCESS.md); the step-by-step record of AI usage is
> in [`PROMPT.md`](PROMPT.md).

---

## 1. How to build and run

Requires Go installed (developed with Go 1.26.4).

```bash
# The reference dataset ("A Christmas Carol", Charles Dickens) is already
# included in this folder; to re-download it:
# curl -L -o AChristmasCarol_CharlesDickens_English.txt \
#   https://raw.githubusercontent.com/FilipeLopesPires/LargeText-WordCount/main/datasets/AChristmasCarol_CharlesDickens/AChristmasCarol_CharlesDickens_English.txt

# Run with the default number of workers (= runtime.NumCPU())
go run . AChristmasCarol_CharlesDickens_English.txt

# Run with an explicit number of workers
go run . AChristmasCarol_CharlesDickens_English.txt 4

# Quick test with the repository's minimal file
go run . small_test.txt

# Tests
go test ./...

# Tests with the race detector
go test -race ./...
```

The output includes `Sequential time:`, `Concurrent time:`, `Speedup:`,
`Equal results: yes/no`, `Distinct words:` and the `Top 20 words:`.

> On Windows, `go test -race` depends on cgo and requires a 64-bit C compiler
> installed (e.g. mingw-w64). Without it, `-race` does not compile. See
> section 12.

---

## 2. Chosen concurrent strategy

**Worker pool + per-worker local maps + final reduction**, with
`sync.WaitGroup`.

1. The file is read into memory **exactly once**.
2. The text is split into lines (`strings.Split` on `"\n"`) — line splitting
   guarantees that **no word is cut** between partitions.
3. The lines are partitioned into **contiguous, disjoint** chunks across the
   workers (ceiling division).
4. Each worker counts into its **own local `map[string]int`**, touching no
   shared state, and stores the result at its **own index** of a partials
   slice.
5. After `wg.Wait()`, a **single goroutine** sums the partials into the final
   map.

The number of workers is configurable via the command-line argument; if
omitted or invalid, `runtime.NumCPU()` is used.

---

## 3. Alternatives considered

| Alternative | Why it was rejected |
|---|---|
| **Global map + `sync.Mutex`** | Serializes the increment, which is precisely the heart of the work → high contention, possibly slower than sequential. Moreover, a Go `map` **panics** under concurrent writes. |
| **`sync.Map`** | Wrong profile: designed for many reads over stable keys. Here the pattern is write-heavy, and `v++` is not atomic → *lost update* risk. |
| **Goroutines with pure channels** | Idiomatic, but sending word-by-word has high overhead and opens deadlock risk; it would add complexity with no clear gain. |

`WaitGroup` and "worker pool" are **not competing alternatives** — they are
distribution/synchronization pieces combined with the local maps.

---

## 4. Why this choice

- **Demonstrable correctness**: disjoint partition + associative and
  commutative sum + the `WaitGroup`'s *happens-before* barrier. The merge
  order does not change the result.
- **Near-zero race risk by construction**: no shared structure is written
  concurrently (see section 10).
- **Synchronization cost O(workers), not O(words)**: synchronize once at the
  end, not on every increment.
- **Better core utilization**, with no lock on the hot path.

---

## 5. Word normalization

The whole definition of "what a word is" lives in `tokenize.go`
(`tokenizeLine`), used **identically** by both versions — which is why they
cannot diverge. Rules:

- **Lowercase**: `strings.ToLower`.
- **Separators**: splits on any rune that is **not** a letter
  (`strings.FieldsFunc` + `unicode.IsLetter`). This removes punctuation and
  also treats **digits and hyphens as separators**.
- **Minimum length**: ignores words with **fewer than 3 characters counted in
  runes** (`utf8.RuneCountInString`, not bytes). This matters for accents:
  `"só"` has 3 *bytes* but 2 *runes*, so it is ignored.
- **Accents are preserved**: `são` and `sao` are distinct keys.

Conscious decision: the assignment asked to "remove simple punctuation"; we
implemented it as **"keep only letters"**, which is stricter and more
predictable (it also removes digits and symbols), at the cost of splitting
hyphenated words in two.

---

## 6. Result comparison

The verification does **not** compare printed output nor just the Top 20 —
a Go `map`'s iteration order is random, which would give false negatives.
Instead:

- `mapsEqual` compares the **complete maps by content** (`len` + every
  key/value).
- Automated test of the assignment's canonical example
  (`casa:3, árvore:2, azul:1, verde:1, útil:1, mas:1, erra:1`).
- **Sequential × concurrent** equivalence test with **1, 2, 4, 8 and 100
  workers**, run under `go test -race` — **clean, no race detected**.

Result: the concurrent map is **exactly equal** to the sequential one.

---

## 7. Time measurement (what was measured)

With `time.Now()` / `time.Since`. Only the **word counting** is measured: the
file is read **once, before** any stopwatch, so **disk I/O does not enter**
the comparison. Both versions receive the same in-memory text — the
measurement is fair. The times below are the **median of 3 runs**.

---

## 8. Measured times

Environment: 12 logical CPUs, Go 1.26.4, Windows 11. Measuring only the
counting.

**Small file — original dataset (163 KB):**

| Version | Time | Speedup |
|---|---|---|
| Sequential | ~2.8 ms | 1.00x |
| Concurrent 1w | ~3.5 ms | 0.81x |
| Concurrent 2w | ~2.8 ms | ~1.0x |
| Concurrent 4w | ~2.7 ms | ~0.85x |
| Concurrent 8w | ~2.4 ms | ~1.0x |

In practice: **no gain**, dominated by noise.

**Large file — dataset concatenated 50x (7.8 MB):**

| Version | Time | Speedup |
|---|---|---|
| Sequential | ~100 ms | 1.00x |
| Concurrent 1w | ~105 ms | 0.95x |
| Concurrent 2w | ~65 ms | 1.6x |
| Concurrent 4w | ~46 ms | 2.2x |
| Concurrent 8w | ~43 ms | 2.2x |

> The large file is **not in the repository**. To reproduce it, concatenate
> the original dataset 50 times into a single `.txt`.

---

## 9. Performance gain / loss analysis

- **Small file**: the overhead (`Split`, spawning goroutines, allocating
  maps, final reduction) matches the useful work, and any gain disappears
  into noise. With 1 worker there is even a slight loss, from the extra cost
  with no parallelism.
- **Large file**: **real speedup** appears, but **saturates at ~2.2x** even
  with 12 CPUs, for three reasons:
  1. **Memory-bound workload**: several cores compete for the same
     memory/cache bandwidth.
  2. **Amdahl's law**: the serial part (initial `Split` + final reduction,
     which **grows** with the number of workers) limits the gain.
  3. **12 logical ≈ 6 physical cores** with hyperthreading.
- **Sweet spot ≈ 4 workers**: captures almost all the gain with less
  overhead. For this workload, `NumCPU()` **overestimates** the ideal number
  of workers.

**Conclusion**: concurrency only pays off **above a file-size threshold**.
Below it, sequential is the right choice.

---

## 10. Race conditions — precautions taken

- **No concurrent writes to shared structures**: each goroutine writes only
  to its local map and to its own index of the partials slice; the final map
  is only written **after** `wg.Wait()`, by a single goroutine.
- **Loop variables passed as goroutine arguments**
  (`func(idx, start, end int)`), avoiding the classic loop-variable capture
  bug (pre-Go 1.22).
- `lines` is only **read**, in disjoint slices.
- **No mutex and no channel on the hot path → no deadlock risk.**
- A Go `map` **panics** under concurrent writes; the local-maps strategy
  **eliminates the risk by construction**, not by luck.
- Validated with `go test -race`: **clean**.

---

## 11. Project structure

```
main.go            # arguments, file reading, time measurement, printing
tokenize.go        # shared pure layer: tokenizeLine, countInto (single source of normalization)
sequential.go      # countSequentialText + CountSequential
concurrent.go      # countConcurrentText + mapsEqual
topn.go            # topN (the 20 most frequent)
compare.go         # diffMaps (divergence diagnostics)
wordcount_test.go  # tests (canonical example, seq×con equivalence, -race)
small_test.txt     # minimal file for smoke testing
META_PROCESS.md    # human + AI arrangement in the process
PROMPT.md          # detailed AI usage record
```

---

## 12. Main difficulties

1. **Fair measurement**: deciding to measure only the counting, reading the
   file once before timing.
2. **`-race` on Windows**: required installing a 64-bit C compiler
   (mingw-w64), because the detector depends on cgo.
3. **Dataset too small**: showed no gain, which motivated creating the large
   file (50x concatenation) just for the performance analysis.
4. **Rune vs byte**: the subtlety in the minimum-length filter
   (`utf8.RuneCountInString`), crucial to handle accents correctly.

---

## 13. Final questions

- **Which AI and environment?** Claude (Opus 4.8), via Claude Code, using
  specialized subagents. Windows 11, Go 1.26.4. Detailed AI usage in
  `PROMPT.md`; the human + AI arrangement in `META_PROCESS.md`.
- **Chosen strategy?** Worker pool with per-worker local maps and final
  reduction, synchronized with `sync.WaitGroup`.
- **Alternatives considered?** Global map with `sync.Mutex`, `sync.Map`, and
  goroutines with pure channels.
- **Why the chosen one?** Demonstrable correctness, near-zero race risk,
  synchronization cost O(workers) rather than O(words), and better core
  utilization.
- **Was the concurrent result exactly equal to the sequential one?** **Yes** —
  verified by content in `mapsEqual` and by tests with 1/2/4/8/100 workers.
- **Did it improve performance?** **Only on large files** (~2.2x). On small
  files, there was **no** gain.
- **Where could a race occur?** With concurrent writes to a shared map
  (panic) or a non-atomic counter increment — exactly what the local-maps
  architecture avoids.
- **Was synchronization necessary?** **Yes**: the `WaitGroup` establishes the
  *happens-before* that guarantees the reduction only reads completed
  partials.
- **Was there contention?** **No**, by design — there is no lock on the hot
  path.
- **Did the AI suggest any problematic solution?** Not as a recommendation:
  the consulting AI **directly recommended** the safe strategy (local maps +
  reduction) already at the choice stage. The problematic options (global map
  with mutex, `sync.Map`) appeared only as **alternatives during the
  investigation**, and the AI itself flagged them as inadequate (contention;
  non-atomic `v++`). What actually required **my correction/adjustment** was
  specific: explicitly documenting the normalization rule (digits/hyphens),
  deciding to measure **only the counting** by reading the file once, and
  ensuring the length filter counts **runes**, not bytes. All recorded in
  `PROMPT.md`.
- **Difference between "using concurrency features" and "building a good
  concurrent solution"?** Using goroutines/mutexes/channels is easy and
  guarantees nothing: it can serialize the work, introduce contention or
  races, and end up **slower** than sequential. A good concurrent solution
  starts from the structure of the problem (disjoint partition + associative
  reduction) to make races **impossible by construction** and
  synchronization **cheap**, and recognizes **when parallelizing is not worth
  it**.

---

## Known limitations and technical debt

- The gain saturates at ~2.2x (memory-bound + serial reduction part); it does
  not scale with core count.
- `NumCPU()` as the default worker count overestimates the ideal for this
  workload (~4).
- The final reduction is serial and grows with the number of workers — with
  many workers it becomes a bottleneck.
- The large file used in the analysis is synthetic (50x concatenation), not a
  real text.
- "Keep only letters" splits hyphenated/digit-containing words into pieces —
  a conscious decision, but divergent from more sophisticated tokenizers.
