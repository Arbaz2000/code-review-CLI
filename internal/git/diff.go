// Package git provides helpers for interacting with the local Git repository.
package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// CheckRepo verifies that the current working directory (or any parent) is
// inside a valid Git work tree.  It runs:
//
//	git rev-parse --is-inside-work-tree
//
// and returns a non-nil error if the command fails or returns unexpected output.
func CheckRepo() error {
	out, err := runGit("rev-parse", "--is-inside-work-tree")
	if err != nil {
		return fmt.Errorf("git repo check failed: %w", err)
	}
	if strings.TrimSpace(out) != "true" {
		return fmt.Errorf("unexpected output from git rev-parse: %q", out)
	}
	return nil
}

// GetStagedDiff runs `git diff --cached` and returns the raw unified diff as a
// string.  An empty string (with a nil error) means there are no staged changes.
func GetStagedDiff() (string, error) {
	out, err := runGit("diff", "--cached")
	if err != nil {
		return "", fmt.Errorf("git diff --cached failed: %w", err)
	}
	return out, nil
}

// runGit is a thin wrapper around exec.Command that runs git with the supplied
// arguments and returns combined stdout output.  Stderr is captured separately
// so it can be included in error messages without polluting the diff output.
func runGit(args ...string) (string, error) {
	cmd := exec.Command("git", args...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("%s", msg)
	}

	return stdout.String(), nil
}
