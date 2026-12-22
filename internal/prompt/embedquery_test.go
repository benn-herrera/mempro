package prompt

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func TestParseEmbeddingQueryInstructions_RejectsMalformed(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{"unknown field", `[{"mach": ["qwen3"], "match": ["qwen3"], "prefix": "p"}]`},
		{"missing match", `[{"prefix": "p"}]`},
		{"empty text", `[{"match": [""], "prefix": "p"}]`},
		{"uppercase text", `[{"match": ["Qwen3"], "prefix": "p"}]`},
		{"empty prefix", `[{"match": ["qwen3"], "prefix": ""}]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("parseEmbeddingQueryInstructions(%s) did not panic", tt.data)
				}
			}()
			parseEmbeddingQueryInstructions([]byte(tt.data))
		})
	}
}

func TestEmbeddingQuery(t *testing.T) {
	const query = "why does the reconcile skip archived threads"
	f, err := os.Open("testdata/embedding-query-cases.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	covered := map[string]bool{}
	dec := json.NewDecoder(f)
	for dec.More() {
		var c struct {
			Name  string  `json:"name"`
			Model string  `json:"model"`
			Match *string `json:"match"`
		}
		if err := dec.Decode(&c); err != nil {
			t.Fatalf("decode case: %v", err)
		}
		t.Run(c.Name, func(t *testing.T) {
			want := query
			if c.Match != nil {
				covered[*c.Match] = true
				i := slices.IndexFunc(embeddingQueryInstructions, func(e embeddingQueryInstruction) bool {
					return slices.Contains(e.Match, *c.Match)
				})
				if i < 0 {
					t.Fatalf("case match %q is in no instruction entry", *c.Match)
				}
				want = embeddingQueryInstructions[i].Prefix + query
			}
			if got := EmbeddingQuery(c.Model, query); got != want {
				t.Errorf("EmbeddingQuery(%q) = %q, want %q", c.Model, got, want)
			}
		})
	}
	for _, e := range embeddingQueryInstructions {
		for _, m := range e.Match {
			if !covered[m] {
				t.Errorf("match text %q in the instruction file is no case's match", m)
			}
		}
	}
}
