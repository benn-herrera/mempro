#### Isolating the model-family surface

Keep the model-family surface narrow and isolated: the memory prompts
(`internal/prompt`, `internal/curator`), output-stream interpretation and embedding
model assumptions, among them recall's cosine bars, which are calibrated for one embedding
model (`internal/recall/scoring`, `internal/turn`). Everything else (the memory store, port
boundaries, the rest of recall scoring, dedup, automatic commits) is model-agnostic and survives
a move to another storage backend cleanly.

