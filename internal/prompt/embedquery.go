package prompt

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

// Test tooling outside Go reads the same file, so the corpus calibration
// embeds queries as recall does.
//
//go:embed embedding-query-instructions.json
var embeddingQueryInstructionsFile []byte

type embeddingQueryInstruction struct {
	Match  []string `json:"match"`
	Prefix string   `json:"prefix"`
}

var embeddingQueryInstructions = parseEmbeddingQueryInstructions(embeddingQueryInstructionsFile)

// parseEmbeddingQueryInstructions panics on malformed input: the input is
// compiled into the binary, so a malformed file is a build defect that every
// test in this package reports. An entry needs at least one match text, each
// non-empty and lowercase, and a non-empty prefix.
func parseEmbeddingQueryInstructions(data []byte) []embeddingQueryInstruction {
	var entries []embeddingQueryInstruction
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&entries); err != nil {
		panic(fmt.Sprintf("embedding-query-instructions.json: %v", err))
	}
	for i, e := range entries {
		if len(e.Match) == 0 {
			panic(fmt.Sprintf("embedding-query-instructions.json: entry %d has no match text", i))
		}
		for _, m := range e.Match {
			if m == "" || m != strings.ToLower(m) {
				panic(fmt.Sprintf("embedding-query-instructions.json: entry %d match text %q is empty or not lowercase", i, m))
			}
		}
		if e.Prefix == "" {
			panic(fmt.Sprintf("embedding-query-instructions.json: entry %d has an empty prefix", i))
		}
	}
	return entries
}

// EmbeddingQuery returns query as the embedding model modelRef, a reference
// opaque to the service, should receive a search query: behind the prefix of
// the first instruction with a match text the lowercased modelRef contains, or
// unchanged when none matches. Documents always go to the model bare.
func EmbeddingQuery(modelRef, query string) string {
	ref := strings.ToLower(modelRef)
	for _, e := range embeddingQueryInstructions {
		for _, m := range e.Match {
			if strings.Contains(ref, m) {
				return e.Prefix + query
			}
		}
	}
	return query
}
