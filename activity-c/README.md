# Activity C — Automated Testing in Go with AI Support

Implementation of the `CountWords` function with automated tests written with
the standard `testing` package. The focus of this activity is **not**
concurrency: it is using an AI tool critically to understand a specification,
generate the function, create the tests, review them, and record the whole
process (see [`PROMPT.md`](PROMPT.md)).

## Running the tests

Requires Go installed. From this activity's folder:

```bash
go test
```

For detailed output (one result per test case):

```bash
go test -v
```

## The `CountWords` function

```go
func CountWords(text string) map[string]int
```

Receives a text and returns a word → frequency map, following the
specification rules:

1. **Lowercase:** the whole text goes through `strings.ToLower` before
   splitting.
2. **Simple punctuation removed:** splitting uses `strings.FieldsFunc`,
   treating as a separator any character that is **not** a letter or digit
   (`unicode.IsLetter` / `unicode.IsNumber`). Commas, periods, exclamation
   marks, question marks, semicolons, etc. disappear — while accented
   characters (`á`, `ú`, `ç`...) are preserved, since they are letters.
3. **Short words ignored:** words with fewer than 3 **characters** are
   discarded. The count uses `utf8.RuneCountInString` (runes), not `len`
   (bytes) — in UTF-8, "útil" has 5 bytes but 4 characters, and "nó" has
   3 bytes but only 2 characters; a byte-based cutoff would get these wrong.
4. **Counting:** each remaining word increments its entry in the map.

The mandatory test input is the Portuguese text given by the assignment; the
function itself is language-agnostic.

## Implemented test cases

| Test | What it verifies |
|---|---|
| `TestCountWordsMinimalCase` | The mandatory minimal case from the specification: the example text produces **exactly** the expected map (`casa: 3`, `árvore: 2`, `azul: 1`, `verde: 1`, `útil: 1`, `mas: 1`, `erra: 1`), compared with `reflect.DeepEqual`. |
| `empty text` | Input `""` produces an empty map (not an unexpected `nil` or a panic). |
| `only short words` | Text containing only 1–2 character words (`a`, `é`, `ia`, `go`...) produces an empty map. |
| `repetitions with mixed case and punctuation` | `Bola! bola? BOLA... BoLa; (bola)` counts `bola: 5` — normalization and punctuation removal combined. |
| `accents preserved and cutoff by characters` | `Ação ação nó até até` → `ação: 2, até: 2`; `nó` (2 characters, 3 bytes) is discarded — catches implementations that cut by bytes. |
| `only punctuation and spaces` | Input with no valid word produces an empty map. |

All tests compare the **complete** produced map against the expected map via
`reflect.DeepEqual` — any missing key, extra key, or wrong count makes the
test fail.

## `go test` output

```
$ go test -v
=== RUN   TestCountWordsMinimalCase
--- PASS: TestCountWordsMinimalCase (0.00s)
=== RUN   TestCountWords
=== RUN   TestCountWords/empty_text
=== RUN   TestCountWords/only_short_words
=== RUN   TestCountWords/repetitions_with_mixed_case_and_punctuation
=== RUN   TestCountWords/accents_preserved_and_cutoff_by_characters,_not_bytes
=== RUN   TestCountWords/only_punctuation_and_spaces
--- PASS: TestCountWords (0.00s)
    --- PASS: TestCountWords/empty_text (0.00s)
    --- PASS: TestCountWords/only_short_words (0.00s)
    --- PASS: TestCountWords/repetitions_with_mixed_case_and_punctuation (0.00s)
    --- PASS: TestCountWords/accents_preserved_and_cutoff_by_characters,_not_bytes (0.00s)
    --- PASS: TestCountWords/only_punctuation_and_spaces (0.00s)
PASS
ok      wordcount       0.756s
```

(Actual output obtained with `go version go1.26.5 windows/amd64`.)

## Known limitations

- Hyphenated words (`guarda-chuva`) are split into two words, since the
  hyphen is neither a letter nor a digit. The specification does not define
  this case; the decision is recorded in `PROMPT.md`.
- Standalone numbers with 3+ digits (`2026`) count as "words". The
  specification does not define this case either.
