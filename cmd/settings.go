/*
Copyright © 2026 GAUTAM SUTHAR iamgautamsuthar@gmail.com
*/

package cmd

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/callmegautam/treegen/internal/config"
)

type settings struct {
	depth      int
	ignore     string
	ignoreFile string
	include    string
	hidden     bool
	sort       string
	dirsFirst  bool
	ascii      bool
	size       bool
	summary    bool
	format     string
	fence      bool
	gitignore  bool
	clipboard  bool
	inject     string
	check      bool
}

func resolve(cmd *cobra.Command, root string) (settings, error) {
	s := settings{
		depth:      depth,
		ignore:     ignore,
		ignoreFile: ignoreFile,
		include:    include,
		hidden:     hidden && !noHidden,
		sort:       sortKey,
		dirsFirst:  dirsFirst,
		ascii:      ascii,
		size:       showSize,
		summary:    summary,
		format:     format,
		fence:      fence,
		gitignore:  useGitIgnore,
		clipboard:  !noClipboard,
		inject:     injectPath,
		check:      check,
	}

	if noConfig {
		return s, nil
	}

	var file *config.Config
	var err error

	if configPath != "" {
		file, err = config.LoadFile(configPath)
	} else {
		file, err = config.Load(root)
		if errors.Is(err, config.ErrNotFound) {
			return s, nil
		}
	}
	if err != nil {
		return s, err
	}

	changed := cmd.Flags().Changed

	override(&s.depth, file.Depth, changed("depth"))
	override(&s.format, file.Format, changed("format"))
	override(&s.fence, file.Fence, changed("fence"))
	override(&s.gitignore, file.GitIgnore, changed("gitignore"))
	override(&s.clipboard, file.Clipboard, changed("no-clipboard"))
	override(&s.hidden, file.Hidden, changed("hidden") || changed("no-hidden"))
	override(&s.sort, file.Sort, changed("sort"))
	override(&s.dirsFirst, file.DirsFirst, changed("dirs-first"))
	override(&s.ascii, file.ASCII, changed("ascii"))
	override(&s.size, file.Size, changed("size"))
	override(&s.summary, file.Summary, changed("summary"))
	override(&s.check, file.Check, changed("check"))

	if file.IgnoreFile != nil && !changed("ignore-file") {
		s.ignoreFile = besideConfig(file, *file.IgnoreFile)
	}
	// --output asks for a different destination, so it wins over a configured inject.
	if file.Inject != nil && !changed("inject") && !changed("output") {
		s.inject = besideConfig(file, *file.Inject)
	}
	if len(file.Include) > 0 && !changed("include") {
		s.include = strings.Join(file.Include, ",")
	}
	if len(file.Ignore) > 0 {
		merged := append([]string{}, file.Ignore...)
		if s.ignore != "" {
			merged = append(merged, s.ignore)
		}
		s.ignore = strings.Join(merged, ",")
	}

	return s, nil
}

func override[T any](target, value *T, isFlagSet bool) {
	if value != nil && !isFlagSet {
		*target = *value
	}
}

// Paths in a config file are relative to that file, not to where treegen runs.
func besideConfig(file *config.Config, path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(filepath.Dir(file.Path), path)
}
