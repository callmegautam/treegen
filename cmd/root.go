/*
Copyright © 2026 GAUTAM SUTHAR iamgautamsuthar@gmail.com
*/

package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"
	"time"

	"github.com/spf13/cobra"

	clipboardutil "github.com/callmegautam/treegen/internal/clipboard"
	"github.com/callmegautam/treegen/internal/tree"
)

var version = "dev"

var (
	depth        int
	ignore       string
	output       string
	format       string
	fence        bool
	noClipboard  bool
	quiet        bool
	useGitIgnore bool
	configPath   string
	noConfig     bool
	ignoreFile   string
	include      string
	hidden       bool
	noHidden     bool
	sortKey      string
	dirsFirst    bool
	ascii        bool
	showSize     bool
	summary      bool
	injectPath   string
	check        bool
)

var rootCmd = &cobra.Command{
	Use:           "treegen [path]",
	Short:         "Generate folder tree and copy to clipboard",
	Args:          cobra.MaximumNArgs(1),
	SilenceUsage:  true,
	SilenceErrors: true,

	RunE: func(cmd *cobra.Command, args []string) error {
		start := time.Now()

		root := "."
		if len(args) == 1 {
			root = args[0]
		}

		settings, err := resolve(cmd, root)
		if err != nil {
			return err
		}

		parsedFormat, err := tree.ParseFormat(settings.format)
		if err != nil {
			return err
		}

		parsedSort, err := tree.ParseSortKey(settings.sort)
		if err != nil {
			return err
		}

		matcher := tree.DefaultMatcher()
		if settings.ignore != "" {
			matcher.Add(strings.Split(settings.ignore, ",")...)
		}

		cfg := tree.Config{
			Root:       root,
			Depth:      settings.depth,
			Ignore:     matcher,
			Fence:      settings.fence,
			Format:     parsedFormat,
			GitIgnore:  settings.gitignore,
			IgnoreFile: settings.ignoreFile,
			NoHidden:   !settings.hidden,
			Sort:       parsedSort,
			MixedDirs:  !settings.dirsFirst,
			ASCII:      settings.ascii,
			Size:       settings.size,
			Summary:    settings.summary,
		}
		if settings.include != "" {
			cfg.Include = tree.NewMatcher(strings.Split(settings.include, ","))
		}

		if settings.check && settings.inject == "" {
			return errors.New("--check needs --inject")
		}
		if settings.inject != "" {
			if output != "" {
				return errors.New("--inject and --output cannot be used together")
			}
			if parsedFormat != tree.FormatText {
				return errors.New("--inject only works with the text format")
			}
			if parsedSort == tree.SortMTime {
				return errors.New("--inject cannot sort by mtime, a fresh checkout changes every mtime")
			}
			cfg.Fence = true
			return runInject(cmd.OutOrStdout(), cmd.ErrOrStderr(), settings.inject, settings.check, cfg)
		}

		result, err := tree.Generate(cfg)
		if err != nil {
			return err
		}

		stdout := cmd.OutOrStdout()
		stderr := cmd.ErrOrStderr()

		if output == "" || !quiet {
			fmt.Fprint(stdout, result.Text)
		}

		printWarnings(stderr, result.Warnings)

		if output != "" {
			if err := os.WriteFile(output, []byte(result.Text), 0o644); err != nil {
				return err
			}
			if !quiet {
				fmt.Fprintf(stdout, "Written to %s\n", output)
			}
		}

		if settings.clipboard && output == "" {
			if err := clipboardutil.CopyToClipboard(result.Text); err != nil {
				fmt.Fprintf(stderr, "warning: could not copy to clipboard: %v\n", err)
			} else if !quiet {
				fmt.Fprintln(stdout, "Copied to clipboard.")
			}
		}

		if !quiet {
			fmt.Fprintf(stdout, "Generated in %v\n", time.Since(start).Round(time.Millisecond))
		}

		return nil
	},
}

func printWarnings(w io.Writer, warnings []error) {
	for _, warn := range warnings {
		fmt.Fprintf(w, "warning: %v\n", warn)
	}
}

// go install cannot set ldflags, but Go records the module version in the binary.
func resolveVersion(linked string, info *debug.BuildInfo) string {
	if linked != "dev" || info == nil || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return linked
	}
	return info.Main.Version
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "treegen: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	info, _ := debug.ReadBuildInfo()
	rootCmd.Version = resolveVersion(version, info)

	rootCmd.Flags().IntVar(&depth, "depth", 0, "Limit folder depth (0 = unlimited)")
	rootCmd.Flags().StringVar(&ignore, "ignore", "", "Comma-separated names or globs to ignore, in addition to the defaults")
	rootCmd.Flags().StringVarP(&output, "output", "o", "", "Write the tree to a file instead of the clipboard")
	rootCmd.Flags().StringVarP(&format, "format", "f", "text", "Output format: text, json or yaml")
	rootCmd.Flags().BoolVar(&fence, "fence", false, "Wrap the output in a markdown code fence")
	rootCmd.Flags().BoolVar(&useGitIgnore, "gitignore", false, "Also skip anything the repository's .gitignore files skip")
	rootCmd.Flags().BoolVar(&noClipboard, "no-clipboard", false, "Print the tree without copying it")
	rootCmd.Flags().BoolVarP(&quiet, "quiet", "q", false, "Print only the tree, no status lines")
	rootCmd.Flags().StringVar(&configPath, "config", "", "Path to a config file, overriding the search")
	rootCmd.Flags().BoolVar(&noConfig, "no-config", false, "Ignore any config file")
	rootCmd.Flags().StringVar(&ignoreFile, "ignore-file", "", "Read more ignore patterns, in gitignore syntax, from a file")
	rootCmd.Flags().StringVar(&include, "include", "", "Comma-separated names or globs, show only matching files")
	rootCmd.Flags().BoolVar(&hidden, "hidden", true, "Show dotfiles and dot directories")
	rootCmd.Flags().BoolVar(&noHidden, "no-hidden", false, "Hide dotfiles and dot directories")
	rootCmd.Flags().StringVar(&sortKey, "sort", "name", "Order entries by name, ext, mtime (newest first) or size (largest first)")
	rootCmd.Flags().BoolVar(&dirsFirst, "dirs-first", true, "List directories before files")
	rootCmd.Flags().BoolVar(&ascii, "ascii", false, "Draw the tree with plain ASCII characters")
	rootCmd.Flags().BoolVar(&showSize, "size", false, "Show file sizes and directory totals")
	rootCmd.Flags().BoolVar(&summary, "summary", false, "Add a count of directories and files")
	rootCmd.Flags().StringVar(&injectPath, "inject", "", "Replace the tree between the treegen markers in a file")
	rootCmd.Flags().BoolVar(&check, "check", false, "With --inject, write nothing and fail if the file is stale")
	rootCmd.MarkFlagsMutuallyExclusive("hidden", "no-hidden")
}
