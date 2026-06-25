package config

import "github.com/hariharen9/envault/internal/env"

// Default returns the default configuration.
func Default() *Config {
	return &Config{
		Vault: VaultConfig{
			Path:            "~/.envault/vault.age",
			MaxSnapshots:    10,
			ScanPatterns:    env.DefaultScanPatterns,
			ExcludePatterns: env.DefaultExcludePatterns,
		},
		Auth: AuthConfig{
			Method:          "passphrase",
			CachePassphrase: false,
			CacheDuration:   "8h",
		},
		UI: UIConfig{
			Color:              true,
			Spinner:            true,
			ConfirmDestructive: true,
			DateFormat:         "relative",
		},
		Sync: SyncConfig{
			Backend:       "",
			AutoSync:      false,
			AutoSyncDelay: "5m",
			Branch:        "main",
			RepoPath:      "vault.age",
			CommitMessage: "envault: update {timestamp}",
		},
		Hooks: HooksConfig{
			AutoInstall: false,
			PostClone:   false,
		},
	}
}
