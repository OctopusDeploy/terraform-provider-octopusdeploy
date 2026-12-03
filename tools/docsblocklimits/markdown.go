package main

import (
	"fmt"
	"regexp"
	"strings"
)

// limits holds a block's item limits. Zero means no limit, as in SDK schemas.
type limits struct {
	Min int
	Max int
}

var (
	nestedHeading = regexp.MustCompile("^### Nested Schema for `([^`]+)`")
	blockLine     = regexp.MustCompile("^(- `([^`]+)` \\(Block (?:List|Set))([^)]*)(\\).*)$")
)

// rewriteMarkdown adds the item limits of each list and set block to its "(Block List|Block Set ...)" note, in the
// format tfplugindocs uses for SDK schemas: "(Block List, Min: 1, Max: 1, Deprecated)". blocks is keyed by the
// block's dotted path, such as "endpoint.authentication". Existing Min and Max notes are replaced, so running it
// again changes nothing. Only the "## Schema" section is changed. It returns the paths of block lines with no entry
// in blocks.
func rewriteMarkdown(content string, blocks map[string]limits) (string, []string) {
	var unmatched []string
	lines := strings.Split(content, "\n")
	inSchema := false
	path := ""
	for i, line := range lines {
		if strings.HasPrefix(line, "## ") {
			inSchema = line == "## Schema"
			path = ""
			continue
		}
		if match := nestedHeading.FindStringSubmatch(line); match != nil {
			path = match[1]
			continue
		}
		match := blockLine.FindStringSubmatch(line)
		if !inSchema || match == nil {
			continue
		}
		blockPath := match[2]
		if path != "" {
			blockPath = path + "." + blockPath
		}
		limit, ok := blocks[blockPath]
		if !ok {
			unmatched = append(unmatched, blockPath)
			continue
		}
		lines[i] = match[1] + qualifiers(match[3], limit) + match[4]
	}
	return strings.Join(lines, "\n"), unmatched
}

// qualifiers rebuilds the ", ..." notes after the block kind: Min and Max first, then any others such as Deprecated.
func qualifiers(existing string, limit limits) string {
	var notes []string
	if limit.Min > 0 {
		notes = append(notes, fmt.Sprintf("Min: %d", limit.Min))
	}
	if limit.Max > 0 {
		notes = append(notes, fmt.Sprintf("Max: %d", limit.Max))
	}
	for _, note := range strings.Split(existing, ", ") {
		if note == "" || strings.HasPrefix(note, "Min: ") || strings.HasPrefix(note, "Max: ") {
			continue
		}
		notes = append(notes, note)
	}
	if len(notes) == 0 {
		return ""
	}
	return ", " + strings.Join(notes, ", ")
}
