package model

import (
	"fmt"
	"strings"
)

// splitFrontmatter splits a "--- yaml --- body" document into the raw yaml block
// and the markdown body. Mirrors tk's hand-rolled parser (avoids a yaml lib
// dependency for the split so bodies with `---` lines survive).
func splitFrontmatter(data []byte) (fm, body string, err error) {
	content := string(data)
	if !strings.HasPrefix(content, "---\n") {
		return "", "", fmt.Errorf("missing frontmatter")
	}
	end := strings.Index(content[4:], "\n---")
	if end == -1 {
		return "", "", fmt.Errorf("unclosed frontmatter")
	}
	fm = content[4 : 4+end]
	rest := content[4+end+4:]
	// Consume the closing "---" line's own newline, then the single blank-line
	// separator buildDoc writes — keeping serialize/parse symmetric so bodies
	// don't accrue a leading blank line on every round-trip.
	rest = strings.TrimPrefix(rest, "\n")
	body = strings.TrimPrefix(rest, "\n")
	return fm, body, nil
}

// buildDoc reassembles a frontmatter block (already yaml-marshalled, trailing
// newline) and a body into a full document.
func buildDoc(fm []byte, body string) []byte {
	var b strings.Builder
	b.WriteString("---\n")
	b.Write(fm)
	if len(fm) == 0 || fm[len(fm)-1] != '\n' {
		b.WriteString("\n")
	}
	b.WriteString("---\n")
	if body != "" {
		b.WriteString("\n")
		b.WriteString(body)
		if !strings.HasSuffix(body, "\n") {
			b.WriteString("\n")
		}
	}
	return []byte(b.String())
}
