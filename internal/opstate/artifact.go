package opstate

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// WriteRecoveredJournal writes the journal records of a rolled-back turn
// as a human-readable artifact in dir, through write (which must replace
// the file atomically), and returns the artifact's path. The bytes are
// preserved, never replayed into canonical: a turn is bytes plus
// non-replayable derivation (symbol extraction, acks, owner selection),
// so replaying the bytes alone would manufacture an internally
// inconsistent store. The user re-supplies the content if still wanted.
//
// The artifact name embeds a content hash, so a re-entered recovery pass
// rewrites the same file byte-identically (idempotent) and distinct
// crashes can never clobber each other's evidence.
func WriteRecoveredJournal(dir, turnID string, records []JournalRecord, write func(path string, data []byte) error) (string, error) {
	content := renderArtifact(turnID, records)
	sum := sha256.Sum256([]byte(content))
	name := fmt.Sprintf("recovered-turn-%s-%s.md", sanitizeName(turnID), hex.EncodeToString(sum[:4]))
	dst := filepath.Join(dir, name)

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("mkdir artifact dir: %w", err)
	}
	if err := write(dst, []byte(content)); err != nil {
		return "", fmt.Errorf("write artifact: %w", err)
	}
	return dst, nil
}

// PreserveTornJournal copies the raw bytes of a journal with no
// well-formed record to dir as torn-journal-<sha8>.jsonl, through write
// (which must replace the file atomically), and returns the copy's path.
// The name is content-hashed, as WriteRecoveredJournal's is, so a
// re-entered recovery pass rewrites the same file. An absent or empty
// journal returns "".
func PreserveTornJournal(dir, journalPath string, write func(path string, data []byte) error) (string, error) {
	raw, err := os.ReadFile(journalPath)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read torn journal: %w", err)
	}
	if len(raw) == 0 {
		return "", nil
	}
	sum := sha256.Sum256(raw)
	dst := filepath.Join(dir, "torn-journal-"+hex.EncodeToString(sum[:4])+".jsonl")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("mkdir artifact dir: %w", err)
	}
	if err := write(dst, raw); err != nil {
		return "", fmt.Errorf("write torn journal: %w", err)
	}
	return dst, nil
}

// renderArtifact formats the journal records as markdown. Fully
// deterministic for a given record set — timestamps come from the
// records themselves, never the wall clock — so a re-entered recovery
// pass renders byte-identical content and lands on the same
// hash-suffixed artifact name.
func renderArtifact(turnID string, records []JournalRecord) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# mempro — recovered turn %s\n\n", turnID)
	b.WriteString("Content journaled before an unclean shutdown. It was rolled back from\n")
	b.WriteString("canonical memory and is preserved here only — it has NOT been replayed.\n")
	b.WriteString("Re-supply it through a normal turn if still wanted.\n")
	for _, r := range records {
		fmt.Fprintf(&b, "\n## %s — turn %s (%s)\n\n", r.Kind, r.Turn, r.At.UTC().Format(time.RFC3339))
		b.Write(r.Bytes)
		if len(r.Bytes) == 0 || r.Bytes[len(r.Bytes)-1] != '\n' {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// sanitizeName keeps a turn id filesystem-safe. Turn ids are internal
// tokens, but this artifact path crosses a boundary (report → banner →
// user), so the check runs regardless.
func sanitizeName(s string) string {
	if s == "" {
		return "unknown"
	}
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			return r
		default:
			return '_'
		}
	}, s)
}
