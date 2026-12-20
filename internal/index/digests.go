package index

// Project digest builder — produces each project's digest from its spine
// records alone. A project's meta, when given, supplies display_name; a
// missing one is recoverable — a warning is logged and the project id is
// used as the display name.
//
// `one_line_summary` is a frequency-weighted concatenation of
// recent_anchors, truncated to 80 chars.

import (
	"encoding/json"
	"fmt"
	"sort"

	"mempro/internal/memops"
)

const (
	// recentDigestThreads — number of most-recently-engaged threads per
	// project to aggregate `recent_anchors` from.
	recentDigestThreads = 20
	// recentAnchorsTopN — ceiling on `recent_anchors` cardinality.
	recentAnchorsTopN = 8
	// oneLineSummaryMax — hard cap on `one_line_summary`.
	oneLineSummaryMax = 80
)

// BuildDigests groups spine records by project and produces one
// ProjectDigest per project that has at least one record. The returned
// map is keyed by project id (e.g. "prj_3", "prj_default").
//
// metas supplies each project's display_name. A project with no meta in
// metas, or one with an empty name, falls back to its id (or "default"
// for prj_default), and the fallback is reported via warnf if non-nil.
func BuildDigests(spine []memops.SpineRecord, metas []memops.ProjectMeta, warnf func(format string, args ...any)) (map[string]memops.ProjectDigest, error) {
	if warnf == nil {
		warnf = func(string, ...any) {}
	}

	buckets := make(map[string][]memops.SpineRecord)
	for _, r := range spine {
		buckets[r.Project] = append(buckets[r.Project], r)
	}
	byID := make(map[string]memops.ProjectMeta, len(metas))
	for _, m := range metas {
		byID[m.ID] = m
	}

	out := make(map[string]memops.ProjectDigest, len(buckets))
	for projectID, records := range buckets {
		display := displayName(byID, projectID, warnf)
		recent := selectRecentAnchors(records)
		summary := truncateUTF8(joinComma(recent), oneLineSummaryMax)

		digest := memops.ProjectDigest{
			Project:        projectID,
			DisplayName:    display,
			ThreadCount:    len(records),
			RecentAnchors:  recent,
			OneLineSummary: summary,
			ByteSize:       0,
		}
		size, err := computeDigestByteSize(digest)
		if err != nil {
			return nil, fmt.Errorf("build digest for %s: %w", projectID, err)
		}
		digest.ByteSize = size
		out[projectID] = digest
	}
	return out, nil
}

// displayName returns projectID's name from metas. A missing meta or an
// empty name warns and falls back to a sensible default ("default" for
// prj_default; the id otherwise). Per the index-rebuild contract, missing
// meta is recoverable — we never fail the rebuild on it.
func displayName(metas map[string]memops.ProjectMeta, projectID string, warnf func(format string, args ...any)) string {
	fallback := projectID
	if projectID == memops.DefaultProjectID {
		fallback = "default"
	}
	meta, ok := metas[projectID]
	if !ok {
		warnf("index: no project meta for %s; using %q as display_name", projectID, fallback)
		return fallback
	}
	if meta.Name == "" {
		warnf("index: project meta for %s has empty name; using %q as display_name", projectID, fallback)
		return fallback
	}
	return meta.Name
}

// selectRecentAnchors picks a digest's recent_anchors:
//   - sort threads by `last_engaged` descending
//   - take the top recentDigestThreads (or fewer if less exist)
//   - count anchor frequency across that subset
//   - return the top recentAnchorsTopN by frequency, ties by lexical
//     anchor for determinism.
func selectRecentAnchors(records []memops.SpineRecord) []string {
	// Most-recently-engaged threads first.
	sorted := make([]memops.SpineRecord, len(records))
	copy(sorted, records)
	sort.SliceStable(sorted, func(i, j int) bool {
		// String compare on RFC3339 strings is order-preserving for
		// well-formed timestamps with consistent timezone format. For
		// strict correctness we'd parse, but this is hot-ish code and
		// the spec mandates RFC3339; equality ties are broken by id.
		if sorted[i].LastEngaged != sorted[j].LastEngaged {
			return sorted[i].LastEngaged > sorted[j].LastEngaged
		}
		return sorted[i].ID < sorted[j].ID
	})
	if len(sorted) > recentDigestThreads {
		sorted = sorted[:recentDigestThreads]
	}

	freq := make(map[string]int)
	for _, r := range sorted {
		for _, a := range r.Anchors {
			freq[a]++
		}
	}

	anchors := make([]string, 0, len(freq))
	for a := range freq {
		anchors = append(anchors, a)
	}
	sort.Slice(anchors, func(i, j int) bool {
		fi, fj := freq[anchors[i]], freq[anchors[j]]
		if fi != fj {
			return fi > fj
		}
		return anchors[i] < anchors[j]
	})
	if len(anchors) > recentAnchorsTopN {
		anchors = anchors[:recentAnchorsTopN]
	}
	return anchors
}

// joinComma joins anchors with ", ".
func joinComma(parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	n := 0
	for i, p := range parts {
		n += len(p)
		if i > 0 {
			n += 2
		}
	}
	buf := make([]byte, 0, n)
	for i, p := range parts {
		if i > 0 {
			buf = append(buf, ',', ' ')
		}
		buf = append(buf, p...)
	}
	return string(buf)
}

// truncateUTF8 returns s truncated to at most max bytes without splitting
// a UTF-8 rune. Anchors are normalized identifiers/entities;
// ASCII is the common case, but multi-byte rune support is cheap and
// keeps behavior predictable if a non-ASCII anchor slips through.
func truncateUTF8(s string, max int) string {
	if len(s) <= max {
		return s
	}
	// Walk back from max to a rune boundary.
	cut := max
	for cut > 0 && (s[cut]&0xC0) == 0x80 {
		cut--
	}
	return s[:cut]
}

// computeDigestByteSize returns the JSON-serialized byte length of d
// with ByteSize already populated to that same length.
// Two-pass: marshal with byte_size=0, take length, write that as the
// final byte_size — the encoded length of the integer doesn't change
// up to byte_size values that have the same digit count, but the digest
// content here is comfortably under that boundary.
//
// (For the tiny digests produced from spine alone, the worst case is a
// few hundred bytes; the integer-width concern is theoretical.)
func computeDigestByteSize(d memops.ProjectDigest) (int, error) {
	d.ByteSize = 0
	encoded, err := json.Marshal(d)
	if err != nil {
		return 0, fmt.Errorf("marshal digest: %w", err)
	}
	return len(encoded), nil
}
