package prompt

import (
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
	Match  string `json:"match"`
	Prefix string `json:"prefix"`
}

var embeddingQueryInstructions = parseEmbeddingQueryInstructions(embeddingQueryInstructionsFile)

// parseEmbeddingQueryInstructions panics on malformed input: the input is
// compiled into the binary, so a malformed file is a build defect that every
// test in this package reports.
func parseEmbeddingQueryInstructions(data []byte) []embeddingQueryInstruction {
	var entries []embeddingQueryInstruction
	if err := json.Unmarshal(data, &entries); err != nil {
		panic(fmt.Sprintf("embedding-query-instructions.json: %v", err))
	}
	return entries
}

// EmbeddingQuery returns query as the embedding model modelRef, a reference
// opaque to the service, should receive a search query: behind the prefix of
// the first instruction whose match the lowercased modelRef contains, or
// unchanged when none matches. Documents always go to the model bare.
func EmbeddingQuery(modelRef, query string) string {
	ref := strings.ToLower(modelRef)
	for _, e := range embeddingQueryInstructions {
		if strings.Contains(ref, e.Match) {
			return e.Prefix + query
		}
	}
	return query
}
