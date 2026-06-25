// Package hooks provides git hooks and shell integration for envault.
package hooks

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const postCheckoutHook = `#!/bin/sh
# envault: auto-pull on branch switch
envault pull --quiet 2>/dev/null || true
`

const preCommitHook = `#!/bin/sh
# envault: warn if .env files are staged
STAGED_ENV=$(git diff --cached --name-only | grep -E '^\\.env' || true)
if [ -n "$STAGED_ENV" ]; then
    echo "⚠ envault: Warning: .env files are staged for commit:"
    echo "$STAGED_ENV"
    echo "These files typically should not be committed."
    echo "Consider adding them to .gitignore."
    echo ""
    echo "To proceed anyway, use: git commit --no-verify"
    exit 1
fi
`

// InstallHooks installs envault git hooks in the given directory.
func InstallHooks(dir string) error {
	hooksDir := filepath.Join(dir, ".git", "hooks")
	if _, err := os.Stat(hooksDir); os.IsNotExist(err) {
		return fmt.Errorf("not a git repository (no .git/hooks directory)")
	}

	// Install post-checkout hook
	if err := installHook(hooksDir, "post-checkout", postCheckoutHook); err != nil {
		return fmt.Errorf("could not install post-checkout hook: %w", err)
	}

	// Install pre-commit hook
	if err := installHook(hooksDir, "pre-commit", preCommitHook); err != nil {
		return fmt.Errorf("could not install pre-commit hook: %w", err)
	}

	return nil
}

// RemoveHooks removes envault git hooks from the given directory.
func RemoveHooks(dir string) error {
	hooksDir := filepath.Join(dir, ".git", "hooks")

	for _, name := range []string{"post-checkout", "pre-commit"} {
		hookPath := filepath.Join(hooksDir, name)
		data, err := os.ReadFile(hookPath)
		if err != nil {
			continue
		}
		if strings.Contains(string(data), "envault") {
			if err := os.Remove(hookPath); err != nil {
				return fmt.Errorf("could not remove %s hook: %w", name, err)
			}
		}
	}

	return nil
}

// IsHooksInstalled checks if envault hooks are installed.
func IsHooksInstalled(dir string) bool {
	hookPath := filepath.Join(dir, ".git", "hooks", "post-checkout")
	data, err := os.ReadFile(hookPath)
	if err != nil {
		return false
	}
	return strings.Contains(string(data), "envault")
}

// InstallGlobalHooks installs envault hooks globally via git template.
func InstallGlobalHooks() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	templateDir := filepath.Join(home, ".git-template", "hooks")
	if err := os.MkdirAll(templateDir, 0755); err != nil {
		return fmt.Errorf("could not create template directory: %w", err)
	}

	if err := installHook(templateDir, "post-checkout", postCheckoutHook); err != nil {
		return err
	}

	return nil
}

func installHook(hooksDir, name, content string) error {
	hookPath := filepath.Join(hooksDir, name)

	// Check if hook already exists
	if data, err := os.ReadFile(hookPath); err == nil {
		if strings.Contains(string(data), "envault") {
			return nil // Already installed
		}
		// Append to existing hook
		content = string(data) + "\n" + content
	}

	return os.WriteFile(hookPath, []byte(content), 0755)
}
