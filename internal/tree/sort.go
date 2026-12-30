/*
Copyright © 2026 GAUTAM SUTHAR iamgautamsuthar@gmail.com
*/

package tree

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

type SortKey string

const (
	SortName  SortKey = "name"
	SortExt   SortKey = "ext"
	SortMTime SortKey = "mtime"
	SortSize  SortKey = "size"
)

func ParseSortKey(s string) (SortKey, error) {
	switch key := SortKey(strings.ToLower(strings.TrimSpace(s))); key {
	case "":
		return SortName, nil
	case SortName, SortExt, SortMTime, SortSize:
		return key, nil
	default:
		return "", fmt.Errorf("unknown sort key %q, expected name, ext, mtime or size", s)
	}
}

func sortNodes(nodes []*Node, key SortKey, dirsFirst bool) {
	slices.SortStableFunc(nodes, func(a, b *Node) int {
		if dirsFirst && a.IsDir != b.IsDir {
			if a.IsDir {
				return -1
			}
			return 1
		}

		var order int
		switch key {
		case SortExt:
			order = strings.Compare(extension(a), extension(b))
		case SortMTime:
			order = b.ModTime.Compare(a.ModTime)
		case SortSize:
			order = cmp.Compare(b.Size, a.Size)
		}

		return cmp.Or(
			order,
			strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)),
			strings.Compare(a.Name, b.Name),
		)
	})
}

func extension(node *Node) string {
	// A leading dot marks a hidden file, not an extension.
	if node.IsDir {
		return ""
	}
	return strings.ToLower(filepath.Ext(strings.TrimPrefix(node.Name, ".")))
}
