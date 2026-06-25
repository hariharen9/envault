package identity

import (
	"fmt"
	"os/exec"
	"strings"
)

// GetGitRemoteURL retrieves the git remote URL for the repository at the given path.
// It tries "origin" first, then falls back to the first available remote.
func GetGitRemoteURL(dir string) (string, error) {
	// Try origin first
	url, err := runGitCommand(dir, "remote", "get-url", "origin")
	if err == nil && url != "" {
		return url, nil
	}

	// Fall back to first remote
	remotes, err := runGitCommand(dir, "remote")
	if err != nil {
		return "", fmt.Errorf("not a git repository or git not installed")
	}

	lines := strings.Split(strings.TrimSpace(remotes), "\n")
	if len(lines) == 0 || lines[0] == "" {
		return "", fmt.Errorf("no git remotes configured")
	}

	// Try the first remote
	url, err = runGitCommand(dir, "remote", "get-url", lines[0])
	if err != nil {
		return "", fmt.Errorf("could not get URL for remote %s: %w", lines[0], err)
	}

	return url, nil
}

// IsGitRepo checks if the given directory is inside a git repository.
func IsGitRepo(dir string) bool {
	_, err := runGitCommand(dir, "rev-parse", "--git-dir")
	return err == nil
}

// IsGitInstalled checks if git is available on PATH.
func IsGitInstalled() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

// GetGitRoot returns the root directory of the git repository.
func GetGitRoot(dir string) (string, error) {
	root, err := runGitCommand(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("not a git repository")
	}
	return root, nil
}

// IsFileTracked checks if a file is tracked by git.
func IsFileTracked(dir, file string) bool {
	_, err := runGitCommand(dir, "ls-files", "--error-unmatch", file)
	return err == nil
}

// IsFileUntracked checks if a file exists but is not tracked by git.
func IsFileUntracked(dir, file string) bool {
	output, err := runGitCommand(dir, "ls-files", "--others", "--exclude-standard", file)
	if err != nil {
		return false
	}
	return strings.TrimSpace(output) != ""
}

func runGitCommand(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir

	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(output)), nil
}
