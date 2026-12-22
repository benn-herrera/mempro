// Package frontmatter splits a markdown file's leading YAML frontmatter
// block from its body.
package frontmatter

import (
	"bytes"
	"fmt"
)

// Delimiter is the literal line that opens and closes a frontmatter block.
const Delimiter = "---"

// Split scans data for the opening Delimiter line, then for the matching
// closing Delimiter line. Returns the frontmatter bytes (excluding the
// delimiters) and the body bytes that follow. A single leading newline
// immediately after the closing delimiter is consumed (the conventional
// blank line) but no further trimming is applied.
//
// The closing delimiter must be matched against an entire line; an
// embedded `---` inside a code block is therefore safe.
//
// Split is strict: a missing opening or closing delimiter is returned as
// an error. Callers that treat frontmatter as optional fall back to the
// original content when this returns a non-nil error.
func Split(data []byte) (fm []byte, body string, err error) {
	if len(data) == 0 {
		return nil, "", fmt.Errorf("frontmatter: file is empty")
	}
	first, rest, _ := bytes.Cut(data, []byte("\n"))
	if !isDelimiter(first) {
		return nil, "", fmt.Errorf("frontmatter: missing opening delimiter %q (got %q)", Delimiter, first)
	}

	var fmBuf bytes.Buffer
	for len(rest) > 0 {
		line, after, _ := bytes.Cut(rest, []byte("\n"))
		if isDelimiter(line) {
			if len(after) > 0 && after[0] == '\n' {
				after = after[1:]
			}
			return fmBuf.Bytes(), string(after), nil
		}
		fmBuf.Write(line)
		fmBuf.WriteByte('\n')
		rest = after
	}
	return nil, "", fmt.Errorf("frontmatter: missing closing delimiter %q", Delimiter)
}

// isDelimiter reports whether line, right-trimmed of spaces and tabs, is
// exactly Delimiter.
func isDelimiter(line []byte) bool {
	return string(bytes.TrimRight(line, " \t")) == Delimiter
}
