package tree

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func body(t *testing.T, cfg Config) string {
	t.Helper()
	text := generate(t, cfg).Text
	return text[strings.Index(text, "\n")+1:]
}

func sized(t *testing.T, root string, files map[string]int) {
	t.Helper()
	for name, size := range files {
		mkTree(t, root, name)
		if err := os.WriteFile(filepath.Join(root, name), make([]byte, size), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestASCII(t *testing.T) {
	root := t.TempDir()
	mkTree(t, root, "cmd/root.go", "go.mod")

	want := "|-- cmd\n|   `-- root.go\n`-- go.mod\n"
	if got := body(t, Config{Root: root, ASCII: true}); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestSizeAndSummary(t *testing.T) {
	root := t.TempDir()
	sized(t, root, map[string]int{"cmd/root.go": 2048, "go.mod": 412})

	got := generate(t, Config{Root: root, Size: true, Summary: true}).Text
	want := filepath.Base(root) + " (2.4K)\n├── cmd (2.0K)\n│   └── root.go (2.0K)\n└── go.mod (412B)\n\n2 directories, 2 files\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}

	shallow := generate(t, Config{Root: root, Size: true, Summary: true, Depth: 1}).Text
	for _, part := range []string{"cmd (0B)", "(412B)\n├", "2 directories, 1 file\n"} {
		if !strings.Contains(shallow, part) {
			t.Errorf("totals should cover only shown entries, missing %q:\n%s", part, shallow)
		}
	}
}

func TestSizeAndSummaryInStructuredOutput(t *testing.T) {
	root := t.TempDir()
	sized(t, root, map[string]int{"a.txt": 5, "empty": 0})

	for format, parts := range map[Format][]string{
		FormatJSON: {`"size": 5`, `"size": 0`, `"directories": 1`, `"files": 2`},
		FormatYAML: {"size: 5", "size: 0", "directories: 1", "files: 2"},
	} {
		got := generate(t, Config{Root: root, Format: format, Size: true, Summary: true}).Text
		for _, part := range parts {
			if !strings.Contains(got, part) {
				t.Errorf("%s missing %q:\n%s", format, part, got)
			}
		}

		plain := generate(t, Config{Root: root, Format: format}).Text
		if strings.Contains(plain, "size") || strings.Contains(plain, "files") {
			t.Errorf("%s should not change without the flags:\n%s", format, plain)
		}
	}
}

func TestHumanSize(t *testing.T) {
	for bytes, want := range map[int64]string{
		0: "0B", 1023: "1023B", 1024: "1.0K", 8294: "8.1K", 12288: "12K",
		1<<20 - 1: "1.0M", 1363149: "1.3M", 1 << 30: "1.0G",
	} {
		if got := humanSize(bytes); got != want {
			t.Errorf("humanSize(%d) = %s, want %s", bytes, got, want)
		}
	}
}

func TestInclude(t *testing.T) {
	root := t.TempDir()
	mkTree(t, root, "a/deep/x.go", "b/x.txt", "c/", "main.go", "notes.md")

	want := "├── a\n│   └── deep\n│       └── x.go\n└── main.go\n"
	if got := body(t, Config{Root: root, Include: NewMatcher([]string{"*.go"})}); got != want {
		t.Errorf("got:\n%s", got)
	}

	// A match below the depth limit still keeps its directory.
	want = "├── a\n└── main.go\n"
	if got := body(t, Config{Root: root, Depth: 1, Include: NewMatcher([]string{"*.go"})}); got != want {
		t.Errorf("got:\n%s", got)
	}
}

func TestNoHidden(t *testing.T) {
	root := t.TempDir()
	mkTree(t, root, ".env", ".github/ci.yml", "main.go")

	if got := body(t, Config{Root: root, NoHidden: true}); got != "└── main.go\n" {
		t.Errorf("got:\n%s", got)
	}
}

func TestFiltersCombine(t *testing.T) {
	root := t.TempDir()
	mkTree(t, root, "out/a.go", "keep.log", "drop.log", "skip.go", "flag.go", ".hidden.go", "main.go", "readme.md")
	for name, content := range map[string]string{
		".gitignore": "*.log\nout/\n",
		"extra":      "!keep.log\n!out/\nskip.go\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	matcher := DefaultMatcher()
	matcher.Add("flag.go")

	got := body(t, Config{
		Root:       root,
		Ignore:     matcher,
		GitIgnore:  true,
		IgnoreFile: filepath.Join(root, "extra"),
		Include:    NewMatcher([]string{"*.go", "*.log"}),
		NoHidden:   true,
	})
	want := "├── out\n│   └── a.go\n├── keep.log\n└── main.go\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestIgnoreFileAlone(t *testing.T) {
	root := t.TempDir()
	mkTree(t, root, "sub/a.tmp", "sub/b.go")
	file := filepath.Join(t.TempDir(), "ignore")
	if err := os.WriteFile(file, []byte("*.tmp\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := body(t, Config{Root: root, IgnoreFile: file}); got != "└── sub\n    └── b.go\n" {
		t.Errorf("got:\n%s", got)
	}

	if _, err := Generate(Config{Root: root, IgnoreFile: file + ".missing"}); err == nil {
		t.Error("a missing ignore file should be an error")
	}
}

func TestSortKeys(t *testing.T) {
	root := t.TempDir()
	sized(t, root, map[string]int{"a.txt": 1, "b.go": 3, "c.md": 2, "d/big": 10})

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, name := range []string{"a.txt", "c.md", "d", "b.go"} {
		at := base.Add(time.Duration(i) * time.Hour)
		if err := os.Chtimes(filepath.Join(root, name), at, at); err != nil {
			t.Fatal(err)
		}
	}

	for _, test := range []struct {
		key   SortKey
		mixed bool
		want  string
	}{
		{SortName, false, "d a.txt b.go c.md"},
		{SortName, true, "a.txt b.go c.md d"},
		{SortExt, false, "d b.go c.md a.txt"},
		{SortExt, true, "d b.go c.md a.txt"},
		{SortMTime, false, "d b.go c.md a.txt"},
		{SortMTime, true, "b.go d c.md a.txt"},
		{SortSize, false, "d b.go c.md a.txt"},
		{SortSize, true, "d b.go c.md a.txt"},
	} {
		var names []string
		for _, line := range strings.Split(body(t, Config{Root: root, Sort: test.key, MixedDirs: test.mixed, Depth: 2}), "\n") {
			if strings.HasPrefix(line, "├── ") || strings.HasPrefix(line, "└── ") {
				names = append(names, strings.Fields(line)[1])
			}
		}
		if got := strings.Join(names, " "); got != test.want {
			t.Errorf("sort %s mixed %v: got %q, want %q", test.key, test.mixed, got, test.want)
		}
	}

	if _, err := ParseSortKey("random"); err == nil {
		t.Error("expected an error for an unknown sort key")
	}
}
