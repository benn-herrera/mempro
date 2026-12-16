package memops

// Event-source names for Delta.Source.
//
// These constants are the canonical spellings of the dotted event names
// that flow through the per-delta context-modification pipeline. The
// on-the-wire values are a documented contract (they also appear in the
// event log) — these constants exist to keep call sites and switch arms
// in sync, not to alias the vocabulary.
const (
	SourceUserPrompt        = "user.prompt"
	SourceModelResponse     = "model.response"
	SourceFSRead            = "fs.read"
	SourceFSWrite           = "fs.write"
	SourceFSCommit          = "fs.commit"
	SourceToolResult        = "tool.result"
	SourceUserShellCapture  = "user.shell-capture"
	SourceThreadFetched     = "thread.fetched"
	SourceDigestRefresh     = "digest.refresh"
	SourceSlashInjected     = "slash.injected"
	SourceDirectiveReloaded = "directive.reloaded"
)
