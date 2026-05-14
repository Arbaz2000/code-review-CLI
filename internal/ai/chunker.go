package ai

import (
	"strings"
)

// DefaultMaxTokens is the approximate token budget per chunk.  Gemini models
// accept very large context windows, but sending enormous payloads degrades
// focus.  30 000 tokens ≈ 120 000 characters leaves ample headroom for the
// system prompt and response.
const DefaultMaxTokens = 30_000

// charsPerToken is a rough heuristic: 1 token ≈ 4 characters of source code.
const charsPerToken = 4

// diffHeader is the prefix that marks the start of a new file in a unified diff.
const diffHeader = "diff --git"

// ChunkDiff splits a unified diff into chunks that individually fit within
// maxTokens (estimated).  It tries hard to split at file boundaries so the
// LLM retains per-file context.
//
// If a single file section already exceeds maxTokens, it falls back to a
// line-based split so nothing is silently dropped.
func ChunkDiff(diff string, maxTokens int) []string {
	if maxTokens <= 0 {
		maxTokens = DefaultMaxTokens
	}

	maxChars := maxTokens * charsPerToken

	// Fast path: the entire diff fits in one chunk.
	if len(diff) <= maxChars {
		return []string{diff}
	}

	sections := splitAtFileBoundaries(diff)
	return buildChunks(sections, maxChars)
}

// splitAtFileBoundaries splits a unified diff into per-file sections,
// each starting with a "diff --git" header.
func splitAtFileBoundaries(diff string) []string {
	lines := strings.Split(diff, "\n")

	var sections []string
	var current strings.Builder

	for i, line := range lines {
		if strings.HasPrefix(line, diffHeader) && i > 0 {
			sections = append(sections, current.String())
			current.Reset()
		}
		current.WriteString(line)
		if i < len(lines)-1 {
			current.WriteByte('\n')
		}
	}

	if current.Len() > 0 {
		sections = append(sections, current.String())
	}

	return sections
}

// buildChunks packs file sections into chunks that each stay below maxChars.
// If a single section is larger than maxChars, it gets force-split by lines.
func buildChunks(sections []string, maxChars int) []string {
	var chunks []string
	var current strings.Builder

	for _, section := range sections {
		// If this single section is already too large, force-split it.
		if len(section) > maxChars {
			// Flush anything accumulated so far.
			if current.Len() > 0 {
				chunks = append(chunks, current.String())
				current.Reset()
			}
			chunks = append(chunks, splitByLines(section, maxChars)...)
			continue
		}

		// If adding this section would exceed the budget, flush current chunk.
		if current.Len()+len(section) > maxChars {
			chunks = append(chunks, current.String())
			current.Reset()
		}

		current.WriteString(section)
	}

	if current.Len() > 0 {
		chunks = append(chunks, current.String())
	}

	return chunks
}

// splitByLines is the fallback splitter for a single oversized file section.
// It splits by lines, keeping each chunk under maxChars.
func splitByLines(text string, maxChars int) []string {
	lines := strings.Split(text, "\n")

	var chunks []string
	var current strings.Builder

	for i, line := range lines {
		lineWithNL := line
		if i < len(lines)-1 {
			lineWithNL += "\n"
		}

		if current.Len()+len(lineWithNL) > maxChars && current.Len() > 0 {
			chunks = append(chunks, current.String())
			current.Reset()
		}

		current.WriteString(lineWithNL)
	}

	if current.Len() > 0 {
		chunks = append(chunks, current.String())
	}

	return chunks
}
