# PROMPT.md — Record of AI Usage

This file records, step by step, how AI was used in the "Concurrent Word
Counter in Go" activity. See also `META_PROCESS.md`, which explains the
human + AI arrangement.

> Note: this record was originally written in Portuguese (the language of the
> course) and later translated to English for consistency with the rest of
> the repository. Program output excerpts are shown as produced by the
> current (English) version of the program.

## AI tool, environment, and versions

- **AI tool:** Claude Code (Anthropic), model Claude Opus 4.8.
  - **Orchestrating-AI** role (steers the conversation, plays the student who
    types the prompts): the main Claude Code session.
  - **Consulting-AI** role (answers the mandatory prompts): Claude Code's own
    specialized subagents — mainly a *Go concurrency/backend specialist*
    profile, plus a *test engineer* and a *technical writer* in specific
    steps.
- **Environment:** Windows 11 Home Single Language (10.0.26200), PowerShell
  5.1 and Git Bash.
- **Go:** `go version go1.26.4 windows/amd64` (installed via conda, env
  `gotools`).
- **Dataset:** *A Christmas Carol* (Charles Dickens), 163,435 bytes,
  downloaded from `github.com/FilipeLopesPires/LargeText-WordCount`.

> Recording convention: each step contains **(a)** the mandatory prompt used,
> **(b)** a summary of the AI's answer, **(c)** the critical evaluation and
> the decision made (what was accepted/rejected and why).

---

## Step 1 — Understanding the problem

**Mandatory prompt sent to the consulting AI:**

> I want to implement in Go a word-frequency counting program over a text
> file. The program must have a sequential version and a concurrent version.
> Explain the problem, the main implementation decisions, and the precautions
> needed to guarantee that both versions produce exactly the same result.
> (+ request to cover: file reading, splitting, normalization, frequency
> storage, the sequential version as reference, and the concurrent version's
> pitfalls.)

**Summary of the answer:**

- The problem is a **map-reduce**: *map* = turning text into normalized
  words; *reduce* = aggregating by counting occurrences. The aggregation is
  **associative and commutative**, and that is precisely what makes the
  problem safely parallelizable — the order in which partial sums happen does
  not change the result.
- **Reading:** idiomatic to use `bufio.Scanner`/`Reader` (streaming) to
  scale; for this file (163 KB) reading everything into memory is also
  acceptable.
- **Tokenization:** define a single rule for "what a word is"; recommends
  `strings.FieldsFunc` + `unicode.IsLetter`, extracted into **one pure
  shared function** used by both versions (makes divergence impossible).
- **Normalization:** `strings.ToLower`, punctuation removal, and **keeping
  accents** (do not strip them unless asked). Identical rule in both
  versions.
- **Storage:** `map[string]int`. In the concurrent version, **per-goroutine
  partial maps** (no shared state) + a final reduction is the safest.
- **Sequential as oracle:** it is the source of truth; validate by comparing
  the maps' **content** (not the printed output — a Go map's iteration order
  is random).
- **Concurrent risks:** (1) *data race* → writing to the same `map` from
  different goroutines causes a **panic** in the Go runtime; (2) a word cut
  at a chunk boundary → splitting by **lines** avoids it; (3) mistaking
  order non-determinism for a bug; (4) incomplete synchronization
  (`WaitGroup`) → partial counts; (5) pipeline deadlock; (6) overhead > gain
  on small files. Recommends the **`-race` detector**.

**Critical evaluation and decisions made:**

- **Accepted:** the shared pure tokenization function architecture — it is
  the structural guarantee that the two versions do not diverge. I will
  implement it this way.
- **Accepted:** splitting by **lines** (not bytes) in the concurrent version,
  so a word is never cut at a boundary. The most important correctness
  precaution.
- **Accepted:** partial maps + final reduction (avoids the concurrent-write
  panic on `map`, which I confirmed is a real risk, not just silent
  corruption).
- **Accepted:** comparing maps by content and running with `-race`.
- **Normalization decision:** I will **keep accents** and ignore words with
  < 3 characters (the assignment's rule). Attention point noted for later:
  the "< 3 characters" filter must count **runes**, not bytes, otherwise
  short accented words would count extra bytes.

---

## Step 2 — Investigating the concurrent alternatives

**Mandatory prompt sent to the consulting AI:**

> In Go, what are the main ways to implement concurrent word-frequency
> counting over a text file? Compare alternatives such as goroutines with
> channels, goroutines with WaitGroup, a global map with Mutex, sync.Map,
> local maps with a final reduction, and a worker pool. For each alternative,
> state advantages, disadvantages, race-condition risks, and synchronization
> cost.

**Suggested alternatives (summary):**

- An important framing the AI brought up: the six alternatives are **not on
  the same axis**. Channels, WaitGroup, and worker pool describe *how to
  distribute the work*; global mutex, sync.Map, and local maps + reduction
  describe *how to aggregate*. In practice you combine one from each axis.

| Alternative | Role | Race in hot phase | Sync cost | Fit |
|---|---|---|---|---|
| Channels | distribute + aggregate | low (risk is deadlock) | moderate (high if per-item) | good w/ coarse granularity |
| WaitGroup | only awaits completion | n/a (complement) | very low | necessary, not sufficient |
| Global map + Mutex | aggregate | zero if done right, panic if not | high (contention) | weak |
| sync.Map | aggregate | lost-update risk on `++` | medium/bad for writes | weak |
| Local maps + reduction | aggregate | near zero | minimal, concentrated | very good |
| Worker pool | distribute | low | amortized | very good |

**Advantages/disadvantages and race risks (key points):**

- **Global map + Mutex:** serializes precisely the increment (the heart of
  the work) → high contention, can end up slower than sequential. A Go `map`
  **panics** under concurrent writes, so a missing lock breaks the program
  (`-race` flags it).
- **sync.Map:** wrong profile (made for many reads / stable keys). `v++` is
  not atomic → *lost update* risk even with sync.Map. Verbose and slower for
  writes.
- **Channels:** elegant and idiomatic; the main risk is **deadlock**
  (forgetting `close`). Antipattern: sending **word by word** through the
  channel (overhead dominates) — send chunks instead.
- **Local maps + reduction:** zero synchronization in the hot phase, no panic
  by construction, scales with cores; the cost is memory (N maps) and the
  sequential final merge.
- **Worker pool:** controls the degree of parallelism (≈ `NumCPU`), avoids a
  goroutine per chunk; combines naturally with local maps + reduction.

**Student's critical observations:**

- I agree with the "distribution × aggregation" framing — it clarified the
  most. The assignment's question mixed the two axes, and separating them
  avoids comparing incomparable things.
- **Rejected** for this problem: global map + Mutex and sync.Map. The reason
  is concrete: the dominant operation is writing/`++` on the same hot keys
  ("the", "and"), which is exactly the worst case for both.
- I noted the per-item channel antipattern; if I use channels, it will be
  with chunks of lines.
- The AI pointed to "worker pool + local maps + reduction" and "channels with
  coarse granularity" as the podium, without settling it. I take that to
  Step 3.

---

## Step 3 — Choosing the strategy

**Mandatory prompt sent to the consulting AI:**

> Considering the problem of counting word frequencies in a text file, which
> concurrent strategy in Go seems most appropriate? Justify considering
> correctness, simplicity, race-condition risk, synchronization cost, and
> performance.

**Summary of the answer:**

A single, settled recommendation: **worker pool sized by
`runtime.NumCPU()`, each worker with a private local map, distribution in
chunks that respect word boundaries, `sync.WaitGroup` for completion, and a
final reduction of the partials.** Justification:

- **Correctness:** associative/commutative aggregation → order does not
  matter; disjoint and complete partition (by lines) → each word counted
  once; `WaitGroup` provides the happens-before between "everyone wrote" and
  "reducer reads". Same pure tokenization function → map equal to the
  sequential one.
- **Simplicity:** clean mental model ("each worker counts its piece, sum at
  the end"); no lock in the hot loop. A global mutex has fewer lines but
  hides contention.
- **Race:** zero in the hot phase (no shared state); residual risk is
  **deadlock** (deterministic, easy to find), covered by `-race`.
- **Synchronization:** O(workers + chunks), not O(words) — no per-word
  barrier.
- **Performance:** the heavy part in true parallel; `NumCPU` matches
  CPU-bound hardware. Honest caveat: for **small files the sequential
  version wins** (pool overhead).

**Recorded decision (the one summarized in the README):**

- I **fully accept** the proposed strategy: **worker pool + local maps +
  final reduction with WaitGroup**. I neither combine it with others nor
  reject it.
- Why: it is the only one where correctness is *demonstrable* (does not
  depend on timing) and at the same time the one that scales best. It matches
  what I had suspected since Step 1.
- Conscious note of the performance caveat: I expect that, for this dataset
  (163 KB), the concurrent version **may not win** — I will measure and
  discuss honestly, not sell a gain that may not exist.

---

## Step 4 — Planning the program

**Mandatory prompt sent to the consulting AI:**

> Propose the structure of a Go program to solve this problem. The program
> must contain a sequential version, a concurrent version, time measurement
> for both versions, result comparison, and printing of the 20 most frequent
> words. Do not write the code yet; describe only the main functions needed.

**Proposed structure (signature summary):**

- Shared pure layer (guarantees an identical rule):
  `normalizeWord(raw) (string, bool)`, `tokenizeLine(line) []string`,
  `countInto(dst, words)`.
- Sequential (reference): `CountSequential(path) (map[string]int, error)`.
- Concurrent: `CountConcurrent(path, numWorkers) (map[string]int, error)`
  orchestrating `readChunks` (producer of line chunks), `worker` (local map +
  WaitGroup), and `reduce` (merging the partials).
- Verification: `mapsEqual(a, b) bool` (compares content, not output) and
  `diffMaps` (debug).
- Presentation: `type wordCount`, `topN(freq, n) []wordCount`,
  `printTop(items)`.
- Measurement/orchestration: a uniform `timeIt(label, fn)` for both versions,
  and `main`.

**Adjustments I made over the proposal:**

- **Accepted** the central decision: an *identical return contract*
  (`map[string]int, error`) in both versions — it is what allows timing and
  comparing with the same scaffolding.
- **Accepted** the shared pure layer as the main correctness safeguard.
- **Scope adjustment:** for Step 5 I will implement only the pure layer +
  sequential + `topN` + `main` with measurement. `readChunks/worker/reduce`
  wait until Step 8.
- **Conscious simplification:** I unified time measurement directly in `main`
  with `time.Now()/Since` instead of a `timeIt` wrapper — less indirection
  for a program this size; the wrapper would be over-engineering here.
- **Deliberately postponed** (as the AI suggested): tree merge, mmap, and
  `chunkSize` flags — premature optimization/complexity. `numWorkers` stays
  configurable by argument (the assignment asks to test with 1/2/4/8).

---

## Step 5 — Implementing the sequential version

**Mandatory prompt sent to the consulting AI:**

> Implement in Go the sequential version of the word counter. The program
> must receive the text file path as a command-line argument, count word
> frequencies, ignore words with fewer than 3 characters, convert to
> lowercase, remove simple punctuation, measure the sequential version's
> execution time, and print the 20 most frequent words. (+ instructions:
> package main, rune-based filter, `FieldsFunc`+`IsLetter`, `topN` with
> tie-break, error handling.)

**AI's answer (summary):** delivered 4 files — `tokenize.go` (pure layer:
`isSeparator`, `tokenizeLine`, `countInto`), `sequential.go`
(`CountSequential` with `bufio.Scanner` and an enlarged buffer), `topn.go`
(`wordCount` + sorted `topN`) and `main.go` (arg, measurement with
`time.Now/Since`, printing). Used `utf8.RuneCountInString` for the < 3
**character** (rune) filter, as requested.

> Honest note: the consulting AI **did not have Go in its environment**, so
> it stated it reviewed the code by reading but did not run it. **I (the
> orchestrator) have Go 1.26.4** and actually compiled/ran it — see evidence
> below.

**Actual verification done by me (not by the AI):**

- `go vet ./...` → no findings.
- `go build ./...` → **OK**.
- `go run . AChristmasCarol_CharlesDickens_English.txt` →
  - sequential time: ~22 ms
  - distinct words: 4307
  - Top 20 correctly sorted: the(1629), and(1082), was(435), his(434),
    scrooge(375), that(351)...

**Problems found and corrections:** no compilation or execution problem at
this step. The program takes the file by argument, handles I/O and
missing-argument errors, normalizes as expected, sorts correctly, and prints
the time. Passed on to critical review (Step 6).

---

## Step 6 — Critical review of the sequential version

**Mandatory prompt sent to a NEW consulting AI (independent reviewer, no
attachment to the code):**

> Review the sequential code below. Check for problems in correctness, word
> normalization, error handling, frequency sorting, and time measurement.
> Suggest improvements, but do not implement the concurrent version yet.

**AI's suggestions (by severity):**

- *Correct praises:* rune-based filter (not bytes), deterministic sorting via
  the tie-break, timing isolating the counting, enlarged scanner buffer.
- **MEDIUM — Normalization:** `!unicode.IsLetter` removes **everything that
  is not a letter**, not just "simple punctuation". Consequence: digits
  become separators (`2024` disappears) and hyphenated/apostrophized words
  split (`guarda-chuva` → `guarda`,`chuva`). It is a *decision* I made
  implicitly and it diverges from the letter of the assignment — it must be
  recorded.
- **MEDIUM — Accents not folded:** `são` and `sao` are distinct keys (correct
  for Portuguese, but it is an assumption to state).
- **MEDIUM — What the clock measures:** the interval includes disk I/O and
  excludes `topN`. If the program were I/O-bound, the seq×concurrent
  comparison could underestimate the gain. Suggests measuring by phases
  (read / count / merge).
- **LOW:** a file with no `\n` overflows the scanner's 4 MB limit;
  `topN(n<0)` would panic; `Close` error ignored.
- *Micro-optimizations (taste):* avoid allocating a `[]string` per line; a
  size-20 heap in `topN`; `ToLower` on the whole line. "Don't optimize
  without measuring."

**ACCEPTED suggestions:**

1. **Explicitly record the normalization rule** (digits and hyphenated words
   are split on purpose). I will document it in the README. I keep
   `!IsLetter` because it is exactly what reproduces the expected output of
   the assignment's small test (where `a`, `é`, `go`, `ia` are ignored for
   having < 3 characters) and "remove simple punctuation" is satisfied.
2. **Care with time measurement:** I decided that in the seq×concurrent
   comparison I will **read the file once into memory and measure only the
   counting** (equivalent in both versions) — this isolates the effect of
   concurrency and avoids the I/O distortion the AI pointed out. Recorded in
   the README (only the *counting* is measured). Restructured in Step 8.
3. **`topN(n<0)`:** added the guard `if n < 0 { n = 0 }`. Cheap robustness
   fix.

**REJECTED / postponed suggestions (with justification):**

- Including digits as word characters → **rejected**: the assignment does not
  ask for it, and including them would change the small test's expected
  counts. I keep the rule and document it.
- Switching to `bufio.ScanWords` because of the giant-line problem →
  **unnecessary**: by reading the whole file with `os.ReadFile` in Step 8
  (to measure only the counting), the scanner's line limit ceases to exist.
  I solve the problem by another route.
- Heap in `topN` and avoiding per-line allocation → **postponed**:
  micro-optimization; the counting dominates, not worth the complexity
  without profiling (I agree with the AI itself).

---

## Step 7 — Correctness test with a small input

**Mandatory prompts sent to the consulting AI (test-engineer profile):**

> (1) Create a small test file to validate the word counting before using the
> main dataset. The file must contain repeated words, uppercase and lowercase
> letters, punctuation, and words with fewer than 3 characters. Also state
> what the expected frequency map should be after applying the rules.
>
> (2) Add to the program a simple way to test the sequential version using a
> small file with a known expected result. The test must check that the
> produced frequencies match the expected result. Do not implement the
> concurrent version yet.

**Small input used (`small_test.txt`, the assignment's canonical example, in
Portuguese):**

```
Casa, casa! A casa é azul.
Árvore; árvore? verde.
Go go Go. IA é útil, mas IA erra.
```

**Expected result:** `casa:3, árvore:2, azul:1, verde:1, útil:1, mas:1,
erra:1` (ignored for having < 3 runes: `a`, `é`, `go`, `ia`).

**AI's answer (summary):** delivered the `small_test.txt` and a **hermetic**
`wordcount_test.go` (uses an embedded string via `t.TempDir()`, so it does
not depend on disk encoding), with 4 tests: the canonical golden case
(compares key by key **and rejects extra keys**), missing file (error), empty
file (empty map), and a unit test of `tokenizeLine` (case, punctuation,
digit, hyphen, accent, exact 3-rune boundary). Warned about **NFC vs NFD**:
if the `.txt` were saved decomposed (NFD), the accent becomes a combining
rune and would break `árvore` — hence the test embeds the string in NFC.

**Result produced (run by me, Go 1.26.4):**

- `go test -v ./...` → **all PASS** (Canonical, MissingFile, EmptyFile,
  TokenizeLine and its 7 sub-cases).
- `go run . small_test.txt` → 7 distinct words, output identical to expected.

**Corrections made:** none — the test passed on the first run. I accepted the
NFC warning (kept `small_test.txt` in UTF-8 NFC, and the hermetic test
shields against the problem). I accepted the suggestion of adding, in the
next step, a **sequential×concurrent equivalence test under `-race`**.

---

## Step 8 — Implementing the concurrent version

**Mandatory prompt sent to the consulting AI (Go agent, same conversation):**

> Starting from the sequential version, implement a concurrent version in Go
> [...]. Use the previously chosen strategy (worker pool + local maps + final
> reduction with sync.WaitGroup). The concurrent version must produce the
> same map as the sequential one, measure the concurrent time, and allow
> configuring the number of workers.
> (+ my constraints: read the file ONCE and measure only the counting;
> extract `countSequentialText`/`countConcurrentText`; `mapsEqual`; rewrite
> `main` with the required output format.)

**Implemented strategy:** `countConcurrentText(text, workers)` splits the
text into lines (`strings.Split` on `\n`), partitions the lines contiguously
across `workers` goroutines, each counting into its **local map**
(`partials[idx]`), `sync.WaitGroup` waits for all, and a
**single-goroutine reduction** sums the partials. `workers < 1` →
`runtime.NumCPU()`.

**Key pieces suggested by the AI and kept:**
- Passing `idx, start, end` as goroutine **arguments** (avoids the classic
  loop-variable capture bug).
- Each goroutine writes only to `partials[idx]` (disjoint indices,
  preallocated slice, no reallocation) → **no concurrent writes**.
- `wg.Wait()` as the *happens-before* barrier before reading the partials.
- I/O off the clock: `os.ReadFile` once, measure only the counting (Step 6
  decision).

**Changes I (the student) made over the suggestion:**
- Added to `wordcount_test.go` the `TestConcurrentMatchesSequential` test,
  which compares `countSequentialText` × `countConcurrentText` for the texts
  {canonical, empty, single line, with CRLF, 500 repeated lines} and workers
  {1, 2, 4, 8, 100}. This was the test-AI suggestion I had accepted in
  Step 7.

**Compilation/execution problems and corrections:**
- No compilation errors. `go vet` clean, `go build` OK.
- **Environment obstacle (solved by me):** Go's `-race` detector requires a
  64-bit C compiler (cgo). The available `C:\MinGW` was 32-bit
  (`64-bit mode not compiled in`). I installed `m2w64-gcc` (64-bit gcc 14.3)
  via conda and then ran `-race`.

**Actual verification (run by me):**
- `go test ./...` → `ok`.
- `go test -race ./...` → **`ok wordfreq` — no race detected** (includes the
  25 equivalence sub-cases).
- `go run -race . AChristmasCarol...txt 8` → `Equal results: yes`, no race
  reported.

**Where a race would be if done wrong (pointed out by the AI) — and why there
is none here:** concurrent writes to the global `map` (→ *panic* in Go) —
avoided, the global one is only filled after `Wait`; writes to the same
`partials` slot — avoided, disjoint indices; reading before completion —
avoided by `Wait`; overlapping/gapped partition — avoided by ceiling division
and line-break boundaries; loop-variable capture — avoided by argument
passing.

---

## Step 9 — Comparing the results

**Mandatory prompt sent to the consulting AI:**

> Add to the program a function to compare the frequency map produced by the
> sequential version with the map produced by the concurrent version. The
> comparison must guarantee that the two maps have exactly the same words
> with the same frequencies. The program must print whether the results are
> equal or different.

**AI's answer (summary):**

- **Confirmed `mapsEqual` is correct and complete** for `map[string]int`,
  with a short proof: scanning `a` guarantees `keys(a) ⊆ keys(b)` with equal
  values; `len(a)==len(b)` closes the only gap — an **extra key in `b`**
  (which scanning `a` would not see) forces `len(b) > len(a)` and fails.
  Hence the "key present in one, absent in the other" case is covered
  (directly by `!ok`; indirectly by `len`).
- Edge cases checked: swapped keys with the same count (caught by `!ok`),
  `nil` vs `{}` (treated as equal — correct, both mean "no words"), no
  `NaN`/`DeepEqual` issue (string keys, int values). Could use `maps.Equal`
  (Go 1.21+), semantically identical.
- Boundary of what it proves: `mapsEqual` validates **equivalence between
  versions**, not **absolute correctness** — since both share
  `tokenizeLine`, a tokenization bug would pass equally in both. Absolute
  correctness rests with the **oracle test** (canonical example), already
  validated.
- Suggested a `diffMaps`/`formatDiff` for **debugging** (listing the
  diverging keys), triggered only when `mapsEqual` says no.

**Decision:**

- **Results matched** in every test (`Equal results: yes`), so `mapsEqual`
  stays as is — the AI proved it is sufficient.
- **Accepted** `diffMaps`/`formatDiff`: I created `compare.go` and wired the
  diff into `main` (prints to stderr only on divergence). Improves
  diagnosability without touching the happy path. Already foreseen in the
  Step 4 plan.
- Recompiled and ran: `go vet`/`go build`/`go test` → OK.

---

## Step 10 — Race-condition analysis

**Mandatory prompt sent to a NEW consulting AI (independent concurrency
reviewer), with the complete `concurrent.go` pasted:**

> Analyze the concurrent version of the program below. Is there any race
> condition? Is any data structure written simultaneously by more than one
> goroutine? Is there deadlock risk? Is the synchronization used necessary?
> Is there unnecessary contention?

**AI's analysis (specific, pointed to concrete code):**

| Question | AI's verdict |
|---|---|
| (a) Actual race | **No** — each goroutine only in its `local`; `partials[idx]` with unique `idx`; `final` only after `Wait` |
| (b) Simultaneous writes to `partials`/`lines` | **No** — disjoint indices, slice without realloc; `lines` is read-only over disjoint slices (immutable string) |
| (c) Deadlock | **No** — no mutex/channel; `Add`/`Done` (via defer)/`Wait` balanced |
| (d) `WaitGroup` necessary | **Yes** — correctness (not reading incomplete partials) + memory-visibility barrier |
| (e) Unnecessary contention | **No** — *sharded map-reduce* pattern, zero locks in the hot phase |

- Highlighted that **loop-variable capture via argument**
  (`func(idx,start,end)`) is where the classic pre-Go 1.22 bug would be, and
  here it is **correct**.
- Mentioned *false sharing* on the `partials` pointers as theoretical and
  **negligible** (each slot is written once, not in a hot loop).
- Made the **concurrency × parallelism** distinction: the code structures
  concurrency; it becomes true parallelism because Go has no GIL and
  `GOMAXPROCS` = cores, with CPU-bound tasks.

**Student's evaluation:** the analysis was **specific** (cited
`partials[idx]`, the `lo/hi` clamp, the `defer wg.Done()`, the backing array
of `lines`), did **not** confuse concurrency with parallelism, and did **not**
suggest superfluous synchronization. No change needed. The recommendation to
"confirm empirically with `-race` on a large text and several workers" I
**had already fulfilled** (Step 8): `go test -race` clean.

**Non-problems noted as performance (not correctness) debt:** balancing by
line count (not by volume) and `strings.Split` materializing all lines.

---

## Step 11 — Tests with different configurations

Pure execution (no prompt). Compiled binary (`go build -o wf.exe .`),
**measuring only the counting** (file already in memory), median of 3 runs.
Machine: **12 logical CPUs**, Go 1.26.4, Windows 11.

**Small file — original dataset (163 KB):**

| Config | Concurrent time | Speedup | Equal |
|---|---|---|---|
| Sequential | ~2.8 ms | — | — |
| 1 worker | ~3.5 ms | 0.81x | yes |
| 2 workers | ~2.8 ms | ~1.0x (noisy 0.69–1.47) | yes |
| 4 workers | ~2.7 ms | ~0.85x | yes |
| 8 workers | ~2.4 ms | ~1.0x | yes |

**Large file — dataset concatenated 50× (7.8 MB):**

| Config | Concurrent time | Speedup | Equal |
|---|---|---|---|
| Sequential | ~100 ms | — | — |
| 1 worker | ~105 ms | 0.95x | yes |
| 2 workers | ~65 ms | 1.6x | yes |
| 4 workers | ~46 ms | 2.2x | yes |
| 8 workers | ~43 ms | 2.2x | yes |

My observations: on the small file the measurement noise (~ms) exceeds any
gain; on the large one real speedup appears, but **saturates at ~2.2x** and
does not scale to 12x. `Equal results: yes` in 100% of the runs. The large
file is temporary (scratchpad), **does not go into the repository** — the
README explains how to reproduce it.

---

## Step 12 — Performance analysis

**Mandatory prompt sent to the consulting AI (with the Step 11 times):**

> Analyze the execution times obtained. Explain why the concurrent version
> was faster, slower, or equivalent to the sequential version. Consider file
> size, goroutine creation cost, synchronization cost, communication cost,
> work division, number of cores, and the overhead of combining the results.

**AI's analysis (summary):**

- **Small × large = Amdahl's law in practice:** on the 163 KB file the fixed
  overhead (`strings.Split`, allocating N maps, spawning goroutines,
  `WaitGroup`, **final reduction**) is on the same order as the useful work
  (~ms) → a tie dominated by noise. On the 7.8 MB one the useful work is
  ~35× larger and the fixed overhead becomes negligible → real speedup.
- **1 worker < 1.0x** is the pure "tax" of the concurrent path without
  parallelism: it does everything the sequential does **plus** the reduction
  (copying the whole partial into the final map). ~19% on the small file,
  ~5% on the large one.
- **Saturation at ~2.2x** despite 12 CPUs: (a) **memory-bound** workload —
  cores compete for the same memory/cache bandwidth, and adding cores does
  not add bandwidth; (b) Amdahl's serial part (`Split` + a **reduction that
  grows with N**) limits and even reverses the 4→8 gain; (c) 12 logical ≈ 6
  physical + hyperthreading, of little use for memory-bound work.
- **Sweet spot ~4 workers**; `workers = NumCPU()` **overestimates** for this
  workload.
- **When it pays off:** only above a size threshold (between 163 KB and
  7.8 MB). Below it, sequential is the right choice.

**Student's critical evaluation:**

- I accept the analysis in full — it is consistent with my numbers and does
  not dress up the result. In particular, I liked that it recognized **the
  final reduction as a serial part that grows with N**, which explains the
  near-zero 4→8 gain.
- I incorporate into the README the honest conclusion: **concurrency only
  wins on large files (~2.2x); on the assignment's original dataset there is
  no gain** — and that is expected, not a bug. I will not "sell" a speedup
  that does not exist for 163 KB.
- Optimization suggestions (avoiding `Split`, pre-sizing maps, dynamic
  balancing) remain **future work** — the AI itself conditioned them on
  profiling (`pprof`) and observed that none of them breaks the
  memory-bandwidth ceiling.

---

## Step 13 — Recording in the README.md

**Mandatory prompt sent to the consulting AI (technical-writer profile):**

> Based on the implementation below and the times obtained, help write a
> short README.md explaining the concurrent strategy used, the alternatives
> considered, how the results were compared, how the time was measured,
> whether there was a performance gain, and what precautions were taken to
> avoid race conditions.

**AI's answer (summary):** delivered a complete README with the 13 required
sections (problem, how to run, strategy, alternatives, justification,
normalization, comparison, measurement, times table, performance analysis,
races, difficulties, and final questions) + a "Limitations and technical
debt" block.

**Student's critical review (the script demands "do not submit without a
critical read"):**

- **IMPORTANT CORRECTION I made:** the draft claimed that "the AI initially
  suggested mutex/`sync.Map` and later corrected itself". That **does not
  match my history** — the consulting AI recommended the safe strategy
  (local maps + reduction) **directly** in Step 3; mutex/`sync.Map` only
  appeared as alternatives already flagged as inadequate in Step 2. I
  rewrote the answer to "Did the AI suggest any problematic solution?" to
  reflect the truth: not as a recommendation; what needed my adjustment was
  specific (normalization, measurement, rune vs byte). The writer itself
  warned me to check this point against `PROMPT.md` before submitting — and
  the check showed it was imprecise.
- I adjusted section references and kept the limitations block (honesty about
  the ~2.2x ceiling and the overestimating `NumCPU()`).

---

## Final synthesis (items from section 22 of the script)

**Additional prompts used:** besides the mandatory prompts (reproduced in
full above), I added **project constraints** to each one in the same turn
(e.g. rune-based filter, measure only the counting, output format) —
recorded with each step. **No** separate debugging prompt was needed: the
code compiled and passed the tests without bug-fixing rounds.

**Accepted suggestions (consolidated):** shared pure tokenization function;
partition by lines; local maps + reduction; passing loop variables as
arguments; `mapsEqual` by content; `diffMaps` for debugging; equivalence test
under `-race`; measuring only the counting; documenting the normalization
rule; `n<0` guard in `topN`.

**Rejected/postponed suggestions (consolidated):** including digits as word
characters (would change the test's expected output); `bufio.ScanWords`
(solved another way by reading the whole file); heap in `topN` and avoiding
per-line allocation (micro-optimization without profiling); performance
optimizations (avoiding `Split`, dynamic balancing) → future work.

**Errors/problems produced by the AI and corrections made by me:**

1. **The consulting AIs did not have Go in their environment** and could not
   compile/run. *Correction:* I (the orchestrating AI, with Go 1.26.4)
   compiled, ran, and validated everything — including `go test -race`. The
   code answers were reviewed and executed by me.
2. **Historical imprecision in the README** (claiming the AI suggested mutex
   first). *Correction:* rewritten to reflect what actually happened (see
   Step 13).
3. No logic bug was introduced by the AI — the strategy and the code passed
   verification (tests, `-race`, the assignment's canonical example).

**Technical decisions made along the implementation:** length filter by
**runes**; **keeping accents**; splitting on **non-letters** (documented);
**reading the file once** and measuring **only the counting**; **local maps +
reduction** as the strategy; **workers by argument** (default `NumCPU()`, but
the measured *sweet spot* is ~4).
