package cmd

import (
	"fmt"
	"os"

	"archreview/internal/filter"
	"archreview/internal/git"

	"github.com/spf13/cobra"
)

var reviewCmd = &cobra.Command{
	Use:   "review",
	Short: "Extract staged changes and print the sanitized diff",
	Long: `The review command runs the full Day 1 pipeline:
  1. Verifies the current directory is a valid Git repository.
  2. Extracts all staged changes via 'git diff --cached'.
  3. Strips noise (lockfiles, vendored deps, generated code).
  4. Prints the clean diff to stdout, ready for further analysis.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Step 1 — ensure we are inside a git repository.
		if err := git.CheckRepo(); err != nil {
			fmt.Fprintln(os.Stderr, "❌  Not a Git repository (or any parent up to mount point).")
			fmt.Fprintln(os.Stderr, "    Run 'git init' or cd into a valid repository first.")
			os.Exit(1)
		}

		// Step 2 — extract the staged diff.
		raw, err := git.GetStagedDiff()
		if err != nil {
			fmt.Fprintln(os.Stderr, "❌  Failed to read staged diff:", err)
			os.Exit(1)
		}

		if raw == "" {
			fmt.Println("ℹ️  No staged changes found. Stage your files using 'git add' before running the review.")
			os.Exit(0)
		}

		// Step 3 — filter out noise.
		clean := filter.Sanitize(raw)

		if clean == "" {
			fmt.Println("ℹ️  All staged changes belong to excluded files (lockfiles, generated code, vendor/).")
			fmt.Println("    Nothing to review.")
			os.Exit(0)
		}

		// Step 4 — print.
		fmt.Print(clean)
	},
}
