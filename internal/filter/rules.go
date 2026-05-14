// Package filter provides sanitization logic that strips noise from a raw git
// diff before it is handed off to downstream analysis (e.g. an LLM).
package filter

import (
	"path/filepath"
	"strings"
)

// excludedPatterns lists glob-style filename patterns that should be stripped
// from the diff.  These are files whose changes carry no architectural signal
// (dependency lockfiles, vendored code, generated protobuf stubs, etc.).
var excludedPatterns = []string{
	"go.sum",
	"go.mod",
	"package-lock.json",
	"yarn.lock",
	"pnpm-lock.yaml",
	"vendor/*",
	"node_modules/*",
	"*.pb.go",
}

// Sanitize parses a unified diff and returns a new diff string that omits
// any file section whose path matches one of the excluded patterns.
//
// A "file section" in a unified diff is delimited by lines that start with
// "diff --git".  Everything from that header until the next "diff --git" line
// (or end of input) belongs to that file.
func Sanitize(raw string) string {
	sections := splitDiffSections(raw)

	var kept []string
	for _, section := range sections {
		path := extractFilePath(section)
		if path == "" || !isExcluded(path) {
			kept = append(kept, section)
		}
	}

	return strings.Join(kept, "")
}

// splitDiffSections splits a unified diff into per-file chunks.  Each chunk
// starts with a "diff --git" header line.
func splitDiffSections(raw string) []string {
	lines := strings.Split(raw, "\n")

	var sections []string
	var current strings.Builder

	for i, line := range lines {
		if strings.HasPrefix(line, "diff --git") && i > 0 {
			sections = append(sections, current.String())
			current.Reset()
		}
		current.WriteString(line)
		// Restore the newline that Split consumed (except after the very last element).
		if i < len(lines)-1 {
			current.WriteByte('\n')
		}
	}

	if current.Len() > 0 {
		sections = append(sections, current.String())
	}

	return sections
}

// extractFilePath returns the file path from a "diff --git a/<path> b/<path>"
// header line.  It prefers the b/ (destination) path to handle renames
// correctly.  Returns an empty string if the header cannot be parsed.
func extractFilePath(section string) string {
	for _, line := range strings.SplitN(section, "\n", 5) {
		if strings.HasPrefix(line, "diff --git ") {
			// Format: diff --git a/<src> b/<dst>
			parts := strings.Fields(line)
			if len(parts) >= 4 {
				// parts[3] is "b/<dst>"
				bPath := parts[3]
				if strings.HasPrefix(bPath, "b/") {
					return bPath[2:]
				}
			}
		}
	}
	return ""
}

// isExcluded returns true if the given file path matches any of the excluded
// patterns.  Pattern matching uses filepath.Match for glob support.
func isExcluded(path string) bool {
	base := filepath.Base(path)

	for _, pattern := range excludedPatterns {
		// First try matching the full (possibly prefixed) path against the pattern.
		if matched, _ := filepath.Match(pattern, path); matched {
			return true
		}
		// Then try matching just the base filename (handles "go.sum" style entries).
		if matched, _ := filepath.Match(pattern, base); matched {
			return true
		}
		// Handle directory prefix patterns like "vendor/*" and "node_modules/*".
		if strings.HasSuffix(pattern, "/*") {
			dir := strings.TrimSuffix(pattern, "/*")
			if strings.HasPrefix(path, dir+"/") || strings.HasPrefix(path, dir+"\\") {
				return true
			}
		}
	}
	return false
}
