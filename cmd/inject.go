/*
Copyright © 2026 GAUTAM SUTHAR iamgautamsuthar@gmail.com
*/

package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/callmegautam/treegen/internal/inject"
	"github.com/callmegautam/treegen/internal/tree"
)

// Writing the tree can change the target's own size, so --size needs another
// pass until the block settles.
const maxInjectPasses = 3

func runInject(stdout, stderr io.Writer, path string, isCheck bool, cfg tree.Config) error {
	for pass := 1; pass <= maxInjectPasses; pass++ {
		doc, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		block, err := inject.Find(string(doc))
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}

		result, err := tree.Generate(cfg)
		if err != nil {
			return err
		}
		if pass == 1 {
			printWarnings(stderr, result.Warnings)
		}

		if block.Matches(result.Text) {
			if !quiet && pass == 1 {
				fmt.Fprintf(stdout, "%s is up to date\n", path)
			}
			return nil
		}

		if isCheck {
			fmt.Fprint(stdout, block.Diff(result.Text))
			return errors.New(path + " is out of date, run treegen --inject to update it")
		}

		if err := os.WriteFile(path, []byte(block.Replace(result.Text)), 0o644); err != nil {
			return err
		}
		if !quiet && pass == 1 {
			fmt.Fprintf(stdout, "Updated %s\n", path)
		}
	}

	return nil
}
