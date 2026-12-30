package inject

import (
	"strings"
	"testing"
)

func TestReplaceKeepsEverythingElse(t *testing.T) {
	doc := "# Title\n\n" + StartMarker + "\nold\n" + EndMarker + "\ntail without newline"

	block, err := Find(doc)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}

	got := block.Replace("new\n")
	want := "# Title\n\n" + StartMarker + "\nnew\n" + EndMarker + "\ntail without newline"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	again, err := Find(got)
	if err != nil || !again.Matches("new\n") {
		t.Errorf("a second pass should find nothing to change, err = %v", err)
	}
}

func TestLineEndingsArePreserved(t *testing.T) {
	doc := "a\r\n" + StartMarker + "\r\n" + EndMarker + "\r\nb\r\n"

	block, err := Find(doc)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}

	got := block.Replace("one\ntwo\n")
	if strings.Count(got, "\n") != strings.Count(got, "\r\n") {
		t.Errorf("mixed line endings: %q", got)
	}
}

func TestMarkersShownInsideAFenceAreSkipped(t *testing.T) {
	example := "````md\n```\n" + StartMarker + "\n" + EndMarker + "\n```\n````\n"
	doc := example + StartMarker + "\n```text\nold\n```\n" + EndMarker + "\n" + example

	block, err := Find(doc)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	if !block.Matches("```text\nold\n```\n") {
		t.Errorf("wrong block picked")
	}
}

func TestBadMarkers(t *testing.T) {
	pair := StartMarker + "\n" + EndMarker + "\n"

	for name, doc := range map[string]string{
		"missing both":     "text\n",
		"missing end":      StartMarker + "\n",
		"missing start":    EndMarker + "\n",
		"out of order":     EndMarker + "\n" + StartMarker + "\n",
		"duplicate pair":   pair + pair,
		"duplicate start":  StartMarker + "\n" + pair,
		"duplicate end":    pair + EndMarker + "\n",
		"only inline text": "use `" + StartMarker + "` and `" + EndMarker + "`\n",
	} {
		if _, err := Find(doc); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestDiffIsShort(t *testing.T) {
	block, err := Find(StartMarker + "\nsame\nold\nsame\n" + EndMarker + "\n")
	if err != nil {
		t.Fatalf("Find: %v", err)
	}

	if got := block.Diff("same\nnew\nsame\n"); got != "- old\n+ new\n" {
		t.Errorf("diff = %q", got)
	}
	if got := block.Diff(strings.Repeat("x\n", 50)); strings.Count(got, "\n") != maxDiffLines+1 {
		t.Errorf("diff should be capped:\n%s", got)
	}
}
