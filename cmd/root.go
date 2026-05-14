package cmd

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "archreview",
	Short: "ArchReview — an architectural linting tool for your Git diffs",
	Long: `ArchReview is a CLI that extracts your staged Git changes and
runs them through an architectural review pipeline.

It acts as a pre-commit gatekeeper, catching structural issues before
they make it into your codebase.`,
}

// Execute is the public entry point called from main.go.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Load .env file if present — silently ignore if missing so the CLI
	// still works when env vars are exported directly.
	_ = godotenv.Load()

	rootCmd.AddCommand(reviewCmd)
}
