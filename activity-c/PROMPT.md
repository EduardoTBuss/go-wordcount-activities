# PROMPT.md — Record of AI Usage

This file records, step by step, how AI was used in Activity C ("Automated
Testing in Go with AI Support"), including the mandatory prompts, summaries of
the answers, what was accepted, what was rejected, and the corrections made
along the way.

> The assignment (and therefore the mandatory prompts) was written in
> Portuguese. The prompts are presented here in English for consistency with
> the rest of the repository; they were issued to the AI following the
> assignment's wording.

## AI tool and environment

- **AI tool:** Claude Code (Anthropic), model Claude Fable 5.
- **Environment:** Windows 11 Home Single Language (10.0.26200), PowerShell
  5.1 and Git Bash.
- **Go:** installed during the activity via winget (GoLang.Go, go 1.26.5).

> Recording convention: each step contains **(a)** the mandatory prompt used,
> **(b)** a summary of the AI's answer, **(c)** the critical evaluation and
> the decisions made.

---

## Step 1 — Understanding the problem

**Mandatory prompt:**

> I want to implement in Go a function CountWords(text string) map[string]int.
> The function must count the frequency of words in a text, convert words to
> lowercase, remove simple punctuation, and ignore words with fewer than 3
> characters. Explain the specification and the main implementation concerns.

**Summary of the AI's answer:**

- The specification has 4 chained rules: normalize to lowercase → split words
  removing punctuation → filter words with < 3 characters → count the
  remaining ones in a `map[string]int`.
- **Concern 1 — what "character" means:** in Go, `len(string)` counts
  **bytes**, not characters. In UTF-8, "é" has 2 bytes and "útil" has 5
  bytes. The "fewer than 3 characters" cutoff must use
  `utf8.RuneCountInString` (or `[]rune`); using `len` produces wrong results
  for accented words (e.g. "nó" has 2 characters but 3 bytes — `len` would
  wrongly keep it).
- **Concern 2 — accented characters are letters:** punctuation removal cannot
  be an "a–z only" filter, otherwise "árvore" would become "rvore". The
  idiomatic approach is `strings.FieldsFunc` with `unicode.IsLetter`, which
  recognizes accented letters.
- **Concern 3 — lowercase before counting:** `strings.ToLower` works for
  accented characters ("Árvore" → "árvore"). Applying it to the whole text at
  once is simpler than word by word.
- **Concern 4 — cases the specification leaves undefined:** hyphens
  ("guarda-chuva"), numbers, and apostrophes are not defined by the
  specification; any decision must be documented.

**Concerns identified / decisions made:**

1. Count characters by **runes**, never by bytes (the central decision of the
   activity).
2. Split words with `strings.FieldsFunc`, treating everything that is not a
   letter or digit as a separator — removes simple punctuation without
   destroying accents.
3. Hyphen treated as a separator (splits into two words) and numbers count as
   words; both recorded as limitations in the README, since the specification
   does not define them.

---

## Step 2 — Implementing the function

**Mandatory prompt:**

> Implement in Go the function CountWords(text string) map[string]int. The
> function must convert words to lowercase, remove simple punctuation, ignore
> words with fewer than 3 characters, and return a map[string]int with the
> word frequencies.

**Code received:** the contents of [`wordcount.go`](wordcount.go) —
`strings.ToLower` on the whole text, `strings.FieldsFunc` with a
"non-letter and non-digit" separator, `utf8.RuneCountInString(w) < 3` filter,
counting into the map.

**Verification (the activity's checklist):**

- ✅ The code compiles (`go build ./...` with no errors).
- ✅ The signature is exactly `func CountWords(text string) map[string]int`.
- ✅ Normalization is correct ("Casa", "casa!" and "CASA" all produce "casa").
- ✅ Short words are ignored ("a", "é", "go", "ia" do not appear in the map).
- ✅ Accents are preserved ("árvore" and "útil" appear accented in the map).

**Structural decision:** the function was placed in a library package
(`package wordcount`) instead of `package main`, because the activity does not
ask for an executable — it asks for a function testable with `go test`. A
`package main` without `func main` does not compile with `go build`.

---

## Step 3 — Creating the automated test

**Mandatory prompt:**

> Create an automated test in Go, using the standard testing package, to
> validate the CountWords function. The test must use the following input:
>
> Casa, casa! A casa é azul.
> Árvore; árvore? verde.
> Go go Go. IA é útil, mas IA erra.
>
> The expected result must be:
> casa: 3, árvore: 2, azul: 1, verde: 1, útil: 1, mas: 1, erra: 1
>
> The test must compare the map produced by the function with the expected
> map and fail on any difference. The test must run with go test.

**Generated test:** `TestCountWordsMinimalCase` in
[`wordcount_test.go`](wordcount_test.go). It builds the input text with `\n`
between the three lines, defines the literal expected map, and compares with
`reflect.DeepEqual` — if **any** key is missing, extra, or has a different
count, the test fails with `t.Errorf` showing both maps.

**Execution result:** `go test` → `PASS` on the first run (full output in the
README).

**Errors found / corrections:** no errors at this step — the Step 2
implementation had already been written with the Step 1 concerns in mind
(runes and accents), which are exactly the points where the minimal case
catches naive implementations ("é" with 2 bytes, accented "árvore"/"útil").

---

## Step 4 — Critical review of the test

**Mandatory prompt:**

> Review the automated test below. Check whether it correctly tests the
> conversion to lowercase, the removal of punctuation, the discarding of
> words with fewer than 3 characters, the counting of repetitions, and the
> complete comparison between the expected map and the produced map.
> (+ the Step 3 test pasted.)

**Summary of the AI's answer:**

- ✅ Lowercase: covered ("Casa"/"casa", "Árvore"/"árvore", "Go"/"go").
- ✅ Punctuation: covered (`,` `!` `.` `;` `?`).
- ✅ Short words: covered ("a", "é", "go", "ia" ignored).
- ✅ Repetitions: covered (casa ×3, árvore ×2, ia/go repeated and discarded).
- ✅ Complete comparison: `reflect.DeepEqual` compares the whole map in both
  directions (missing AND extra keys), which is what the specification
  requires — printing and eyeballing is not enough.
- ⚠️ Suggestions: (1) the minimal test alone does not cover empty text or
  degenerate inputs; (2) `nó` (2 runes, 3 bytes) would be a good case to
  prove the cutoff is by characters and not bytes; (3) use subtests
  (`t.Run`) for the additional cases, with descriptive names.

**Decisions:**

- **Accepted:** all three suggestions — they became the structure of Step 5.
- **Rejected:** the suggestion of using an external assertion library
  (e.g. `testify`) was considered and discarded: the activity requires the
  **standard** `testing` package, and `reflect.DeepEqual` solves the
  comparison with no dependencies.
- **Verdict:** the minimal test faithfully verifies the specification for the
  given case, but needs the additional cases to cover the edges.

---

## Step 5 — Adding new test cases

**Mandatory prompt:**

> Suggest three more test cases for the CountWords function. The tests must
> cover different situations, such as empty text, text containing only short
> words, and text with repeated words in different combinations of uppercase,
> lowercase, and punctuation.

**Cases suggested by the AI and implemented** (the activity requires ≥ 2
beyond the minimum; 5 were implemented, as subtests of `TestCountWords`):

1. **Empty text** → empty map.
2. **Only short words** (`A é o eu ai IA go dá`) → empty map.
3. **Repetitions with mixed case/punctuation**
   (`Bola! bola? BOLA... BoLa; (bola)`) → `bola: 5`.
4. **Accents + rune-based cutoff** (`Ação ação nó até até`) →
   `ação: 2, até: 2`, with `nó` discarded — this case fails on
   implementations that use `len()`.
5. **Only punctuation and spaces** → empty map.

**Technical detail recorded:** the "empty text" case compares against
`map[string]int{}` and passes because the implementation always returns a map
initialized with `make` — if it returned `nil`, `reflect.DeepEqual` would
flag the difference between a `nil` map and an empty map. This behavior was
verified on purpose.

---

## Step 6 — Final review

**Mandatory prompt:**

> Analyze the complete code of the CountWords function and its tests. Check
> whether the tests are sufficient to validate the specification and whether
> any important case is not covered.
> (+ the complete code of wordcount.go and wordcount_test.go pasted.)

**Final suggestions from the AI:**

- The tests cover the specification's 4 rules and the relevant edges (empty,
  only short words, only punctuation, mixed case, accents, runes vs bytes).
- Cases flagged as **not covered** (and consciously left out for being
  outside the specification): hyphens, apostrophes ("d'água"), numbers, and
  exotic Unicode characters (emoji, ideograms).
- Optional improvement suggestion: `t.Helper()`/messages with a map `diff`.
  **Rejected** — for tests of this size, `t.Errorf` showing both complete
  maps already makes any failure obvious, and less code is clearer.

**Changes made:** no code changes after the final review; the known
limitations were recorded in the README.

**Known limitations:**

- Hyphens split words (`guarda-chuva` → `guarda` + `chuva`).
- Numbers with 3+ digits count as words.
- Apostrophes follow the same general rule (separator).

---

## Additional prompts

- Request to run `go test -v` and record the real output in the README
  (execution and recording, not code generation).
- Request to translate the repository's documentation and identifiers to
  English (documentation change only; the mandatory Portuguese test input was
  kept as specified by the assignment).
- No other code prompt was needed beyond the mandatory ones.

## Errors produced by the AI and student corrections

- No compilation or logic error reached the final code. The point that
  **would** have been a classic error — cutting words by `len()` (bytes)
  instead of runes — was identified in Step 1 and avoided from the first
  version; the `nó` subtest exists precisely to prevent a regression there.
- The critical evaluation focused on rejecting suggestions that added
  complexity without benefit (external assertion library, diff helpers) and
  on documenting the cases the specification does not define, instead of
  silently "inventing" a behavior.
