# AI Usage Report

## Context

This activity is part of a course focused on the use of AI tools in software
development ("vibe coding"). The assignment explicitly proposes solving the
problem with the help of an AI tool and requires this AI usage report.

The code was generated with AI assistance and **critically reviewed**, not
just accepted. In particular, the first generated version claimed that the
concurrent version was faster than the sequential one — an incorrect claim,
caused by bias in the single-shot measurement. The error was identified and
corrected (see step 5 and the `README.md`), reinforcing that the AI usage
here was accompanied by validation.

## Tool, environment, and version

- **AI tool:** Claude Code (Anthropic's CLI), model **Claude Opus 4.8**.
- **Operating system:** Windows 11.
- **Language / runtime:** Go **1.22** (declared in `go.mod`).
- **Dataset:** `AChristmasCarol_CharlesDickens_English.txt` (~163 KB),
  downloaded from the LargeText-WordCount repository.

## Steps completed (what the AI did)

1. **Reading the assignment** and defining the strategy: a shared
   tokenization function to guarantee identical maps, and a fan-out/fan-in
   model with partial maps for the concurrent version.
2. **Implementation** of the Go files:
   - `wordcount.go` — `tokenize` (lowercase, punctuation removal, ignore
     < 3), `merge`, `equalMaps`;
   - `sequential.go` — sequential counting;
   - `concurrent.go` — line-based splitting, goroutines with local maps,
     `sync.WaitGroup`, final merge;
   - `main.go` — arguments (file + workers), time measurement, comparison,
     and Top-20 printing.
3. **Tests** (`wordcount_test.go`): tokenization, sequential counting, and
   sequential × concurrent equality for several worker counts.
4. **Automated verification:**
   - `go vet ./...` — no warnings;
   - `go test ./...` — 3/3 passing;
   - `go test -race ./...` — no data races in the concurrent version;
   - execution on the dataset with workers = 1, 2, 4 and 8 — in all cases
     `Equal results: yes` (4307 distinct words).
5. **Honest performance analysis:** the single-shot output of `main.go`
   suggested the concurrent version was faster, but averaging several
   alternated runs showed that, for a file of this size, the concurrent
   version is **slightly slower** than the sequential one. The "faster" from
   the single shot is an execution-order artifact (the function that runs
   second benefits from a warmed-up cache/allocator). The correct
   conclusion — recorded in the `README.md` — is that concurrency would only
   pay off on much larger files.

## Notes

- The whole implementation, the tests, and the writing of the
  README/report were conducted with AI assistance, following the activity's
  assignment.
- Correctness was confirmed by actual execution (automated tests + program
  output + race detector), not just by code inspection.
- The timing analysis was revised after noticing the single-shot measurement
  bias, so that the report and the README reflect the real behavior and not
  the first impression.
