/*
Copyright © 2026 GAUTAM SUTHAR iamgautamsuthar@gmail.com
*/

package tree

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/callmegautam/treegen/internal/gitignore"
)

type Node struct {
	Name      string
	Children  []*Node
	IsDir     bool
	IsSymlink bool
	Target    string
	Size      int64
	ModTime   time.Time
	Err       error
}

type Result struct {
	Text     string
	Warnings []error
}

type Config struct {
	Root      string
	Depth     int
	Ignore    *Matcher
	Fence     bool
	Format    Format
	GitIgnore bool

	// IgnoreFile holds gitignore-syntax patterns that are applied on top of GitIgnore.
	IgnoreFile string
	Include    *Matcher
	NoHidden   bool

	Sort      SortKey
	MixedDirs bool
	ASCII     bool
	Size      bool
	Summary   bool
}

type walker struct {
	cfg       Config
	sem       chan struct{}
	useIgnore bool
}

func Generate(cfg Config) (Result, error) {
	root := cfg.Root
	if root == "" {
		wd, err := os.Getwd()
		if err != nil {
			return Result{}, err
		}
		root = wd
	}

	abs, err := filepath.Abs(root)
	if err != nil {
		return Result{}, err
	}

	info, err := os.Stat(abs)
	if err != nil {
		return Result{}, err
	}
	if !info.IsDir() {
		return Result{}, fmt.Errorf("%s is not a directory", abs)
	}

	if cfg.Ignore == nil {
		cfg.Ignore = DefaultMatcher()
	}

	w := &walker{
		cfg:       cfg,
		sem:       make(chan struct{}, runtime.NumCPU()),
		useIgnore: cfg.GitIgnore || cfg.IgnoreFile != "",
	}

	ignores := gitignore.NewStack()
	if cfg.GitIgnore {
		if err := ignores.PushDir(abs); err != nil {
			return Result{}, err
		}
	}
	if cfg.IgnoreFile != "" {
		set, err := gitignore.ParseFile(cfg.IgnoreFile)
		if err != nil {
			return Result{}, fmt.Errorf("ignore file: %w", err)
		}
		ignores.Override(abs, set)
	}

	rootNode := w.build(abs, 0, ignores)
	warnings := collectErrors(rootNode, rootName(abs))
	if cfg.Include != nil {
		prune(rootNode, cfg.Include)
	}
	finalize(rootNode, 0, cfg)

	if cfg.Format != "" && cfg.Format != FormatText {
		text, err := marshal(rootNode, cfg)
		if err != nil {
			return Result{}, err
		}
		return Result{Text: text, Warnings: warnings}, nil
	}

	return Result{Text: renderText(rootNode, rootName(abs), cfg), Warnings: warnings}, nil
}

func rootName(abs string) string {
	name := filepath.Base(abs)
	if name == "." || name == string(filepath.Separator) {
		return abs
	}
	return name
}

func (w *walker) build(path string, level int, ignores *gitignore.Stack) *Node {
	info, err := os.Lstat(path)
	if err != nil {
		return &Node{Name: filepath.Base(path), Err: err}
	}

	node := &Node{
		Name:      info.Name(),
		IsSymlink: info.Mode()&os.ModeSymlink != 0,
		IsDir:     info.IsDir(),
		ModTime:   info.ModTime(),
	}
	if !node.IsDir {
		node.Size = info.Size()
	}

	if node.IsSymlink {
		node.Target, _ = os.Readlink(path)
		if node.Target == "" {
			node.Target = "?"
		}
		return node
	}

	if !node.IsDir {
		return node
	}

	// Include has to see below the depth limit to know which directories hold a match.
	if w.cfg.Include == nil && w.cfg.Depth > 0 && level >= w.cfg.Depth {
		return node
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		node.Err = err
		return node
	}

	if w.cfg.GitIgnore && level > 0 {
		scoped := ignores.Clone()
		if err := scoped.PushDir(path); err == nil {
			ignores = scoped
		}
	}

	var wg sync.WaitGroup
	var mu sync.Mutex

	appendChild := func(child *Node) {
		mu.Lock()
		node.Children = append(node.Children, child)
		mu.Unlock()
	}

	for _, entry := range entries {
		if w.cfg.Ignore.Match(entry.Name()) {
			continue
		}

		if w.cfg.NoHidden && strings.HasPrefix(entry.Name(), ".") {
			continue
		}

		childPath := filepath.Join(path, entry.Name())

		if w.useIgnore && ignores.Ignored(childPath, entry.IsDir()) {
			continue
		}

		select {
		case w.sem <- struct{}{}:
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() { <-w.sem }()
				appendChild(w.build(childPath, level+1, ignores))
			}()
		default:
			appendChild(w.build(childPath, level+1, ignores))
		}
	}

	wg.Wait()

	return node
}

func collectErrors(root *Node, rootLabel string) []error {
	var errs []error
	var walk func(n *Node, path string)
	walk = func(n *Node, path string) {
		if n.Err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", path, n.Err))
		}
		for _, c := range n.Children {
			walk(c, filepath.Join(path, c.Name))
		}
	}
	walk(root, rootLabel)
	return errs
}

// prune runs before finalize trims to the depth limit, which would otherwise
// remove the matches that justify keeping a directory.
func prune(node *Node, include *Matcher) {
	kept := node.Children[:0]
	for _, child := range node.Children {
		if child.IsDir {
			prune(child, include)
			// An unreadable directory stays, since it may well hold a match.
			if child.Err == nil && len(child.Children) == 0 {
				continue
			}
		} else if !include.Match(child.Name) {
			continue
		}
		kept = append(kept, child)
	}
	node.Children = kept
}

// finalize sizes and sorts only what the depth limit leaves visible.
func finalize(node *Node, level int, cfg Config) {
	if cfg.Depth > 0 && level >= cfg.Depth {
		node.Children = nil
	}

	for _, child := range node.Children {
		finalize(child, level+1, cfg)
		node.Size += child.Size
	}

	sortNodes(node.Children, cfg.Sort, !cfg.MixedDirs)
}
