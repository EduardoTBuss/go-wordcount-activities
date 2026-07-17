package main

import (
	"fmt"
	"sort"
	"strings"
)

// diffMaps returns human-readable lines describing every key whose count
// differs between a and b (including keys present on only one side). It is a
// debugging aid, used only when mapsEqual flags a divergence. The output is
// sorted to be deterministic.
func diffMaps(a, b map[string]int) []string {
	// Union of both sides' keys, to also catch keys missing from one of them.
	keys := make(map[string]struct{}, len(a)+len(b))
	for k := range a {
		keys[k] = struct{}{}
	}
	for k := range b {
		keys[k] = struct{}{}
	}

	sorted := make([]string, 0, len(keys))
	for k := range keys {
		sorted = append(sorted, k)
	}
	sort.Strings(sorted)

	var diffs []string
	for _, k := range sorted {
		av, aok := a[k]
		bv, bok := b[k]
		switch {
		case aok && !bok:
			diffs = append(diffs, fmt.Sprintf("%-20s seq=%d  con=(missing)", k, av))
		case !aok && bok:
			diffs = append(diffs, fmt.Sprintf("%-20s seq=(missing)  con=%d", k, bv))
		case av != bv:
			diffs = append(diffs, fmt.Sprintf("%-20s seq=%d  con=%d", k, av, bv))
		}
	}
	return diffs
}

// formatDiff joins the diff lines, limiting the output so a huge divergence
// does not flood the terminal.
func formatDiff(diffs []string, max int) string {
	if len(diffs) == 0 {
		return "(no differences)"
	}
	shown := diffs
	extra := 0
	if len(diffs) > max {
		shown = diffs[:max]
		extra = len(diffs) - max
	}
	out := strings.Join(shown, "\n")
	if extra > 0 {
		out += fmt.Sprintf("\n... (+%d differences omitted)", extra)
	}
	return out
}
