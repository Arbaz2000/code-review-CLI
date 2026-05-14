package cmd

import (
	"context"
	"fmt"
	"os"

	"archreview/internal/ai"
	"archreview/internal/filter"
	"archreview/internal/git"

	"github.com/spf13/cobra"
)

// modelFlag holds the --model flag value.
var modelFlag string

var reviewCmd = &cobra.Command{
	Use:   "review",
	Short: "Review staged changes for architectural issues using AI",
	Long: `The review command runs the full ArchReview pipeline:
  1. Verifies the current directory is a valid Git repository.
  2. Extracts all staged changes via 'git diff --cached'.
  3. Strips noise (lockfiles, vendored deps, generated code).
  4. Chunks the diff if it exceeds optimal token limits.
  5. Sends each chunk to the Gemini API for architectural review.
  6. Prints the AI's structured feedback to stdout.`,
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

		// Step 4 — initialize the AI client.
		ctx := context.Background()
		client, err := ai.NewClient(ctx, modelFlag)
		if err != nil {
			fmt.Fprintln(os.Stderr, "❌  AI client initialization failed:", err)
			os.Exit(1)
		}

		// Step 5 — send the diff for review.
		fmt.Println("🔍  Analyzing staged changes with", modelFlag, "...")
		fmt.Println()

		review, err := client.ReviewCode(ctx, clean)
		if err != nil {
			fmt.Fprintln(os.Stderr, "❌  AI review failed:", err)
			os.Exit(1)
		}

		// Step 6 — print the response.
		fmt.Println(review)
	},
}

func init() {
	reviewCmd.Flags().StringVar(&modelFlag, "model", "gemini-2.0-flash", "Gemini model to use (e.g. gemini-2.0-flash, gemini-2.5-pro)")
}
