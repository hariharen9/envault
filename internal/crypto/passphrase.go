package crypto

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

// PromptPassphrase prompts the user for a passphrase with echo suppression.
func PromptPassphrase(prompt string) (string, error) {
	fmt.Fprint(os.Stderr, prompt)

	fd := int(os.Stdin.Fd())
	if term.IsTerminal(fd) {
		password, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr) // newline after password
		if err != nil {
			return "", fmt.Errorf("could not read passphrase: %w", err)
		}
		return string(password), nil
	}

	// Fallback for non-TTY (piped input)
	var password string
	_, err := fmt.Fscanln(os.Stdin, &password)
	if err != nil {
		return "", fmt.Errorf("could not read passphrase from stdin: %w", err)
	}
	return strings.TrimSpace(password), nil
}

// PromptNewPassphrase prompts for a new passphrase with confirmation.
func PromptNewPassphrase() (string, error) {
	pass, err := PromptPassphrase("  Enter passphrase: ")
	if err != nil {
		return "", err
	}

	if len(pass) < 8 {
		return "", fmt.Errorf("passphrase must be at least 8 characters")
	}

	confirm, err := PromptPassphrase("  Confirm:          ")
	if err != nil {
		return "", err
	}

	if pass != confirm {
		return "", fmt.Errorf("passphrases do not match")
	}

	return pass, nil
}

// IsTerminal checks if the given file descriptor is a terminal.
func IsTerminal(fd int) bool {
	return term.IsTerminal(fd)
}

// IsStdinTerminal checks if stdin is a terminal.
func IsStdinTerminal() bool {
	return term.IsTerminal(int(os.Stdin.Fd()))
}
