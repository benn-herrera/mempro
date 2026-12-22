package prompt

import "strings"

// qwen3EmbeddingQueryTask is the task named in a Qwen3-Embedding query instruction.
const qwen3EmbeddingQueryTask = "Given the current turn of a coding agent's work (the user's request, the agent's latest output and tool results), retrieve records of the agent's past work on the same or a related problem"

// EmbeddingQuery returns query as the embedding model modelRef, a
// reference opaque to the service, should receive a search query. A Qwen3-Embedding
// model takes a query behind an instruction, in the model card's
// "Instruct: <task>\nQuery:<query>" form, and a document bare; any other
// model takes the query unchanged.
func EmbeddingQuery(modelRef, query string) string {
	if !strings.Contains(strings.ToLower(modelRef), "qwen3-embedding") {
		return query
	}
	return "Instruct: " + qwen3EmbeddingQueryTask + "\nQuery:" + query
}
