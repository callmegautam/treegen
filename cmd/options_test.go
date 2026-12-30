package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/callmegautam/treegen/internal/scaffold"
)

const markers = "# Title\n\n<!-- treegen:start -->\n<!-- treegen:end -->\n\ntail\n"

func put(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestInjectAndCheck(t *testing.T) {
	root := fixture(t)
	readme := filepath.Join(root, "README.md")
	put(t, readme, markers)

	if _, _, err := run(t, root, "--inject", readme, "--check"); err == nil {
		t.Error("--check should fail on a stale block")
	}
	if read(t, readme) != markers {
		t.Error("--check must not write")
	}

	stdout, _, err := run(t, root, "--inject", readme)
	if err != nil {
		t.Fatalf("inject: %v", err)
	}
	if strings.Contains(stdout, "Copied to clipboard") {
		t.Error("injecting should skip the clipboard")
	}
	first := read(t, readme)
	if !strings.Contains(first, "<!-- treegen:start -->\n```text\n") || !strings.HasSuffix(first, "```\n<!-- treegen:end -->\n\ntail\n") {
		t.Errorf("unexpected document:\n%s", first)
	}

	if _, _, err := run(t, root, "--inject", readme); err != nil || read(t, readme) != first {
		t.Errorf("a second inject should change nothing, err = %v", err)
	}
	if _, _, err := run(t, root, "--inject", readme, "--check"); err != nil {
		t.Errorf("--check after inject: %v", err)
	}
}

func TestInjectSettlesWithSize(t *testing.T) {
	root := fixture(t)
	readme := filepath.Join(root, "README.md")
	put(t, readme, markers)

	if _, _, err := run(t, root, "--inject", readme, "--size"); err != nil {
		t.Fatalf("inject: %v", err)
	}
	if _, _, err := run(t, root, "--inject", readme, "--size", "--check"); err != nil {
		t.Errorf("--check after inject: %v", err)
	}
}

func TestInjectFromConfig(t *testing.T) {
	root := fixture(t)
	readme := filepath.Join(root, "README.md")
	put(t, readme, markers)
	put(t, filepath.Join(root, ".treegenrc"), "inject: README.md\ncheck: true\n")

	if _, _, err := run(t, root); err == nil {
		t.Error("check from the config should fail on a stale block")
	}
	if _, _, err := run(t, root, "--check=false"); err != nil {
		t.Fatalf("inject: %v", err)
	}
	if _, _, err := run(t, root); err != nil {
		t.Errorf("check after inject: %v", err)
	}
}

func TestInjectRejectsBadCombinations(t *testing.T) {
	root := fixture(t)
	readme := filepath.Join(root, "README.md")
	put(t, readme, markers)

	for _, args := range [][]string{
		{"--check"},
		{"--inject", readme, "--format", "json"},
		{"--inject", readme, "--sort", "mtime"},
		{"--inject", readme, "--output", filepath.Join(root, "o")},
		{"--inject", filepath.Join(root, "main.go")},
		{"--hidden", "--no-hidden"},
		{"--sort", "random"},
	} {
		if _, _, err := run(t, append([]string{root, "--no-clipboard"}, args...)...); err == nil {
			t.Errorf("%v should fail", args)
		}
	}
}

func TestNewOptionsFromConfig(t *testing.T) {
	root := fixture(t)
	put(t, filepath.Join(root, ".env"), "x")
	put(t, filepath.Join(root, "skip.go"), "x")
	put(t, filepath.Join(root, ".treegenignore"), "skip.go\n")
	put(t, filepath.Join(root, ".treegenrc"), `ignore-file: .treegenignore
include: ["*.go"]
hidden: false
sort: size
dirs-first: false
ascii: true
size: true
summary: true
`)

	stdout, _, err := run(t, root, "--no-clipboard", "--quiet")
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	for _, want := range []string{"|-- ", "main.go (1B)", "directories"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("missing %q:\n%s", want, stdout)
		}
	}
	for _, unwanted := range []string{"skip.go", ".env", "bundle.js"} {
		if strings.Contains(stdout, unwanted) {
			t.Errorf("unexpected %q:\n%s", unwanted, stdout)
		}
	}
}

func TestOutputRoundTripsThroughNew(t *testing.T) {
	root := fixture(t)

	for _, args := range [][]string{{"--ascii"}, {"--size", "--summary", "--fence"}, {"--ascii", "--size"}} {
		stdout, _, err := run(t, append([]string{root, "--no-clipboard", "--quiet"}, args...)...)
		if err != nil {
			t.Fatalf("Execute: %v", err)
		}

		entries, err := scaffold.Parse(strings.NewReader(stdout))
		if err != nil {
			t.Fatalf("Parse %v: %v", args, err)
		}

		var paths []string
		for _, entry := range entries {
			paths = append(paths, filepath.ToSlash(entry.Path))
		}
		name := filepath.Base(root)
		want := strings.Join([]string{name, name + "/cmd", name + "/cmd/root.go", name + "/dist", name + "/dist/bundle.js", name + "/main.go"}, " ")
		if got := strings.Join(paths, " "); got != want {
			t.Errorf("%v: got %q, want %q", args, got, want)
		}
	}
}
