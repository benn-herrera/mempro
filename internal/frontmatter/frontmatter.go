// Package frontmatter splits a markdown file's leading YAML frontmatter
// block from its body.
package frontmatter

import (
	"bufio"
	"bytes"
	"fmt"
	"strings"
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
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	if !scanner.Scan() {
		return nil, "", fmt.Errorf("frontmatter: file is empty")
	}
	if strings.TrimRight(scanner.Text(), " \t") != Delimiter {
		return nil, "", fmt.Errorf("frontmatter: missing opening delimiter %q (got %q)",
			Delimiter, scanner.Text())
	}

	var fmBuf bytes.Buffer
	closed := false
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimRight(line, " \t") == Delimiter {
			closed = true
			break
		}
		fmBuf.WriteString(line)
		fmBuf.WriteByte('\n')
	}
	if err := scanner.Err(); err != nil {
		return nil, "", fmt.Errorf("frontmatter: scan: %w", err)
	}
	if !closed {
		return nil, "", fmt.Errorf("frontmatter: missing closing delimiter %q", Delimiter)
	}

	bodyOffset := bodyStart(data)
	if bodyOffset < 0 {
		return nil, "", fmt.Errorf("frontmatter: closing delimiter not located in data")
	}
	bodyBytes := data[bodyOffset:]
	if len(bodyBytes) > 0 && bodyBytes[0] == '\n' {
		bodyBytes = bodyBytes[1:]
	}
	return fmBuf.Bytes(), string(bodyBytes), nil
}

// bodyStart returns the byte offset in data of the first byte after the
// closing `---` line of the frontmatter, or -1 if the structure is not
// well-formed.
func bodyStart(data []byte) int {
	openEnd := lineStartingWith(data, 0, Delimiter)
	if openEnd < 0 {
		return -1
	}
	closeEnd := lineStartingWith(data, openEnd, Delimiter)
	if closeEnd < 0 {
		return -1
	}
	return closeEnd
}

// lineStartingWith finds the next line that, after right-trimming
// spaces and tabs, equals prefix exactly, starting search at offset
// start. Returns the offset of the first byte after that line's
// terminating `\n`, or -1 if no such line exists.
func lineStartingWith(data []byte, start int, prefix string) int {
	i := start
	for i < len(data) {
		j := i
		for j < len(data) && data[j] != '\n' {
			j++
		}
		line := data[i:j]
		trimmed := strings.TrimRight(string(line), " \t")
		if trimmed == prefix {
			if j < len(data) {
				return j + 1
			}
			return j
		}
		if j >= len(data) {
			return -1
		}
		i = j + 1
	}
	return -1
}
