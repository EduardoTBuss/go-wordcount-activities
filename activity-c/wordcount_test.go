package wordcount

import (
	"reflect"
	"testing"
)

// TestCountWordsMinimalCase is the mandatory minimal test case from the
// specification: it compares the produced map against the exact expected map.
// The input text is the one given by the assignment (in Portuguese).
func TestCountWordsMinimalCase(t *testing.T) {
	text := "Casa, casa! A casa é azul.\n" +
		"Árvore; árvore? verde.\n" +
		"Go go Go. IA é útil, mas IA erra."

	want := map[string]int{
		"casa":   3,
		"árvore": 2,
		"azul":   1,
		"verde":  1,
		"útil":   1,
		"mas":    1,
		"erra":   1,
	}

	got := CountWords(text)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("CountWords() = %v; want %v", got, want)
	}
}

// TestCountWords covers additional cases beyond the mandatory minimum.
func TestCountWords(t *testing.T) {
	tests := []struct {
		name string
		text string
		want map[string]int
	}{
		{
			name: "empty text",
			text: "",
			want: map[string]int{},
		},
		{
			name: "only short words",
			text: "A é o eu ai IA go dá",
			want: map[string]int{},
		},
		{
			name: "repetitions with mixed case and punctuation",
			text: "Bola! bola? BOLA... BoLa; (bola)",
			want: map[string]int{"bola": 5},
		},
		{
			name: "accents preserved and cutoff by characters, not bytes",
			text: "Ação ação nó até até",
			// "nó" has 2 characters (3 bytes in UTF-8) and must be ignored;
			// a byte-based cutoff would wrongly keep it.
			want: map[string]int{"ação": 2, "até": 2},
		},
		{
			name: "only punctuation and spaces",
			text: "... ,,, !!! ;; ?? --",
			want: map[string]int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CountWords(tt.text)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("CountWords(%q) = %v; want %v", tt.text, got, tt.want)
			}
		})
	}
}
