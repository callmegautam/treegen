/*
Copyright © 2026 GAUTAM SUTHAR iamgautamsuthar@gmail.com
*/

package tree

import (
	"fmt"
	"strings"
)

type charset struct {
	branch, last, pipe, space string
}

var (
	unicodeChars = charset{branch: "├── ", last: "└── ", pipe: "│   ", space: "    "}
	asciiChars   = charset{branch: "|-- ", last: "`-- ", pipe: "|   ", space: "    "}
)

type renderer struct {
	builder strings.Builder
	chars   charset
	size    bool
}

func renderText(root *Node, name string, cfg Config) string {
	r := &renderer{chars: unicodeChars, size: cfg.Size}
	if cfg.ASCII {
		r.chars = asciiChars
	}

	if cfg.Fence {
		r.builder.WriteString("```text\n")
	}

	r.builder.WriteString(name + r.sizeSuffix(root) + "\n")
	r.children(root, "")

	if cfg.Summary {
		dirs, files := count(root)
		r.builder.WriteString("\n" + plural(dirs, "directory", "directories") + ", " + plural(files, "file", "files") + "\n")
	}

	if cfg.Fence {
		r.builder.WriteString("```\n")
	}

	return r.builder.String()
}

func (r *renderer) children(node *Node, prefix string) {
	for i, child := range node.Children {
		connector, indent := r.chars.branch, r.chars.pipe
		if i == len(node.Children)-1 {
			connector, indent = r.chars.last, r.chars.space
		}

		r.builder.WriteString(prefix + connector + child.Name)
		if child.IsSymlink {
			r.builder.WriteString(" -> " + child.Target)
		}
		r.builder.WriteString(r.sizeSuffix(child))
		if child.Err != nil {
			r.builder.WriteString(" [unreadable]")
		}
		r.builder.WriteString("\n")

		r.children(child, prefix+indent)
	}
}

func (r *renderer) sizeSuffix(node *Node) string {
	if !r.size {
		return ""
	}
	return " (" + humanSize(node.Size) + ")"
}

func humanSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%dB", bytes)
	}

	value := float64(bytes) / unit
	suffixes := "KMGTPE"
	i := 0
	// 1023.5 and up would print as "1024K".
	for value >= unit-0.5 && i < len(suffixes)-1 {
		value /= unit
		i++
	}

	if value < 9.95 {
		return fmt.Sprintf("%.1f%c", value, suffixes[i])
	}
	return fmt.Sprintf("%.0f%c", value, suffixes[i])
}

// The root counts as a directory, because it is printed too.
func count(node *Node) (dirs, files int) {
	if node.IsDir {
		dirs = 1
	} else {
		files = 1
	}
	for _, child := range node.Children {
		childDirs, childFiles := count(child)
		dirs += childDirs
		files += childFiles
	}
	return dirs, files
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
