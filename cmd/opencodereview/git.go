// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package main

import (
	"fmt"
	"os/exec"
	"strings"
)

func runGitCmd(repoDir string, args ...string) ([]byte, error) {
	fullArgs := append([]string{"-C", repoDir}, args...)
	cmd := exec.Command("git", fullArgs...)
	return cmd.CombinedOutput()
}

// runGitCmdStdout is like runGitCmd but returns stdout only. Use it when the
// output is consumed as data (e.g. a resolved path) so git's stderr warnings
// (permissions, deprecations, config notices) can't pollute the result.
func runGitCmdStdout(repoDir string, args ...string) ([]byte, error) {
	fullArgs := append([]string{"-C", repoDir}, args...)
	cmd := exec.Command("git", fullArgs...)
	return cmd.Output()
}

func getCommitMessage(repoDir, commit string) (string, error) {
	// stdout only: CombinedOutput would prepend git warnings / GIT_TRACE
	// lines to the commit message, which ocr review --commit then sends
	// to the LLM as the review background.
	out, err := runGitCmdStdout(repoDir, "log", "-1", "--format=%B", "--end-of-options", commit)
	if err != nil {
		return "", fmt.Errorf("git log failed: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// fetchOrigin updates remote-tracking refs from origin. Remote name is
// hardcoded so --fetch cannot be turned into an arbitrary git fetch.
// No origin remote: skip (local-only / unborn remotes).
func fetchOrigin(repoDir string) error {
	if _, err := runGitCmdStdout(repoDir, "remote", "get-url", "origin"); err != nil {
		return nil
	}
	out, err := runGitCmd(repoDir, "fetch", "--prune", "origin")
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return fmt.Errorf("git fetch origin failed: %s", msg)
		}
		return fmt.Errorf("git fetch origin failed: %w", err)
	}
	return nil
}
