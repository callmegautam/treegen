/*
Copyright © 2026 GAUTAM SUTHAR iamgautamsuthar@gmail.com
*/

package inject

import (
	"errors"
	"fmt"
	"strings"
)

const (
	StartMarker = "<!-- treegen:start -->"
	EndMarker   = "<!-- treegen:end -->"
)

const maxDiffLines = 20

// Block is the part of a document between the two marker lines.
type Block struct {
	doc        string
	start, end int
	newline    string
}

// Find locates the marker pair. Markers count only on a line of their own, and
// ones shown inside a code fence, as documentation, are passed over.
func Find(doc string) (Block, error) {
	block := Block{doc: doc, start: -1, end: -1, newline: "\n"}
	fence := ""
	offset := 0

	for number, line := range strings.SplitAfter(doc, "\n") {
		text := strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
		isOpen := block.start >= 0 && block.end < 0

		switch {
		case fence != "":
			if closes(text, fence) {
				fence = ""
			}
		case text == StartMarker:
			if block.start >= 0 {
				return Block{}, fmt.Errorf("line %d: a second %s marker", number+1, StartMarker)
			}
			block.start = offset + len(line)
			if strings.HasSuffix(line, "\r\n") {
				block.newline = "\r\n"
			}
		case text == EndMarker:
			if block.start < 0 {
				return Block{}, fmt.Errorf("line %d: %s comes before %s", number+1, EndMarker, StartMarker)
			}
			if block.end >= 0 {
				return Block{}, fmt.Errorf("line %d: a second %s marker", number+1, EndMarker)
			}
			block.end = offset
		case !isOpen:
			fence = opening(text)
		}

		offset += len(line)
	}

	switch {
	case block.start < 0:
		return Block{}, errors.New("no " + StartMarker + " marker found")
	case block.end < 0:
		return Block{}, errors.New("no " + EndMarker + " marker after " + StartMarker)
	}

	return block, nil
}

func opening(line string) string {
	for _, char := range []string{"`", "~"} {
		run := len(line) - len(strings.TrimLeft(line, char))
		if run >= 3 {
			return line[:run]
		}
	}
	return ""
}

func closes(line, fence string) bool {
	return strings.HasPrefix(line, fence) && strings.Trim(line, fence[:1]) == ""
}

// Replace returns the document with the block swapped for content, using the
// document's line endings.
func (b Block) Replace(content string) string {
	return b.doc[:b.start] + b.convert(content) + b.doc[b.end:]
}

func (b Block) Matches(content string) bool {
	return b.doc[b.start:b.end] == b.convert(content)
}

func (b Block) convert(content string) string {
	return strings.ReplaceAll(content, "\n", b.newline)
}

// Diff shows the changed middle of the block, with - for the file and + for
// the current tree.
func (b Block) Diff(content string) string {
	old := lines(b.doc[b.start:b.end])
	updated := lines(content)

	for len(old) > 0 && len(updated) > 0 && old[0] == updated[0] {
		old, updated = old[1:], updated[1:]
	}
	for len(old) > 0 && len(updated) > 0 && old[len(old)-1] == updated[len(updated)-1] {
		old, updated = old[:len(old)-1], updated[:len(updated)-1]
	}

	var diff []string
	for _, line := range old {
		diff = append(diff, "- "+line)
	}
	for _, line := range updated {
		diff = append(diff, "+ "+line)
	}

	if extra := len(diff) - maxDiffLines; extra > 0 {
		diff = append(diff[:maxDiffLines], fmt.Sprintf("... %d more lines", extra))
	}
	if len(diff) == 0 {
		return "only the line endings differ\n"
	}

	return strings.Join(diff, "\n") + "\n"
}

func lines(s string) []string {
	s = strings.TrimSuffix(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}
