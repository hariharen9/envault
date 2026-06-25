package crypto

import (
	"fmt"
	"os"
	"time"

	"github.com/zalando/go-keyring"
)

const (
	keychainService = "envault"
	keychainAccount = "vault-passphrase"
)

// KeychainManager handles OS keychain operations for passphrase caching.
type KeychainManager struct {
	enabled  bool
	duration time.Duration
}

// NewKeychainManager creates a new keychain manager.
func NewKeychainManager(enabled bool, duration time.Duration) *KeychainManager {
	return &KeychainManager{
		enabled:  enabled,
		duration: duration,
	}
}

// CachePassphrase stores the passphrase in the OS keychain.
func (k *KeychainManager) CachePassphrase(passphrase string) error {
	if !k.enabled {
		return nil
	}

	// Don't cache if not running in a terminal
	if !IsStdinTerminal() {
		return nil
	}

	err := keyring.Set(keychainService, keychainAccount, passphrase)
	if err != nil {
		return fmt.Errorf("could not cache passphrase in keychain: %w", err)
	}

	return nil
}

// GetCachedPassphrase retrieves the cached passphrase from the OS keychain.
func (k *KeychainManager) GetCachedPassphrase() (string, error) {
	if !k.enabled {
		return "", fmt.Errorf("passphrase caching is disabled")
	}

	passphrase, err := keyring.Get(keychainService, keychainAccount)
	if err != nil {
		return "", fmt.Errorf("no cached passphrase found")
	}

	return passphrase, nil
}

// ClearCachedPassphrase removes the cached passphrase from the OS keychain.
func (k *KeychainManager) ClearCachedPassphrase() error {
	err := keyring.Delete(keychainService, keychainAccount)
	if err != nil {
		return fmt.Errorf("could not clear cached passphrase: %w", err)
	}
	return nil
}

// GetOrPromptPassphrase tries the cache first, then prompts the user.
func (k *KeychainManager) GetOrPromptPassphrase() (string, error) {
	// Try cache first
	if k.enabled {
		if pass, err := k.GetCachedPassphrase(); err == nil && pass != "" {
			return pass, nil
		}
	}

	// Prompt user
	pass, err := PromptPassphrase("  Enter passphrase: ")
	if err != nil {
		return "", err
	}

	// Cache if enabled
	if k.enabled {
		_ = k.CachePassphrase(pass)
	}

	return pass, nil
}

// GetIdentityFromConfig creates the appropriate crypto identity based on config.
func GetIdentityFromConfig(method, sshKeyPath, identityPath string, keychainMgr *KeychainManager) (Identity, error) {
	switch method {
	case "passphrase", "":
		passphrase, err := keychainMgr.GetOrPromptPassphrase()
		if err != nil {
			return nil, err
		}
		return NewPassphraseIdentity(passphrase), nil

	case "ssh":
		if sshKeyPath == "" {
			// Try common SSH key paths
			home, _ := os.UserHomeDir()
			for _, name := range []string{"id_ed25519", "id_rsa"} {
				path := fmt.Sprintf("%s/.ssh/%s", home, name)
				if _, err := os.Stat(path); err == nil {
					sshKeyPath = path
					break
				}
			}
			if sshKeyPath == "" {
				return nil, fmt.Errorf("no SSH key found. Specify with --ssh-key")
			}
		}
		return NewSSHKeyIdentity(sshKeyPath)

	case "identity":
		if identityPath == "" {
			return nil, fmt.Errorf("identity file path required. Specify with --identity")
		}
		return NewAgeFileIdentity(identityPath), nil

	default:
		return nil, fmt.Errorf("unknown authentication method: %s", method)
	}
}
