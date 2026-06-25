package commands

import (
	"fmt"
	"strings"
	"time"

	"github.com/hariharen9/envault/internal/crypto"
	"github.com/hariharen9/envault/internal/env"
	"github.com/hariharen9/envault/internal/identity"
	"github.com/hariharen9/envault/internal/tui"
	"github.com/hariharen9/envault/internal/vault"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add <KEY>=<VALUE>",
	Short: "Add or update a single secret in the vault",
	Long:  "Modify a specific secret directly in the vault without needing a local .env file.",
	RunE:  runAdd,
	Args:  cobra.MinimumNArgs(1),
}

var (
	addEnv  string
	addFile string
)

func init() {
	addCmd.Flags().StringVar(&addEnv, "env", "default", "Target environment")
	addCmd.Flags().StringVar(&addFile, "file", ".env", "Target file within environment")
}

func runAdd(cmd *cobra.Command, args []string) error {
	vaultPath, err := getVaultPath()
	if err != nil {
		return err
	}

	dir, err := identity.GetWorkingDir()
	if err != nil {
		return err
	}

	resolver := identity.NewResolver(dir)
	resolution, err := resolver.Resolve()
	if err != nil {
		return fmt.Errorf("could not determine project identity: %w", err)
	}

	keychainMgr := crypto.NewKeychainManager(cfg.Auth.CachePassphrase, 0)
	ident, err := crypto.GetIdentityFromConfig(cfg.Auth.Method, cfg.Auth.SSHKey, cfg.Auth.IdentityFile, keychainMgr)
	if err != nil {
		return err
	}

	vm := vault.NewVaultManager(vaultPath)
	v, err := vm.Open(ident)
	if err != nil {
		return err
	}

	project := v.GetOrCreateProject(resolution.ID, resolution.Name)
	project.UpdatedAt = time.Now().UTC()
	environment := project.GetEnvironment(addEnv)
	envFile := environment.GetFile(addFile)

	// Get latest content
	var content string
	if snap := envFile.LatestSnapshot(); snap != nil {
		content = snap.Content
	}

	parsed := env.Parse(content)

	// Process all arguments (can be multiple KEY=VALUE)
	added := 0
	updated := 0

	for _, arg := range args {
		idx := strings.Index(arg, "=")
		if idx < 0 {
			printer.Warningf("Skipping invalid argument (missing =): %s", arg)
			continue
		}

		key := strings.TrimSpace(arg[:idx])
		value := strings.TrimSpace(arg[idx+1:])

		_, exists := parsed.Get(key)
		parsed.Set(key, value)
		
		if exists {
			updated++
		} else {
			added++
		}
	}

	if added == 0 && updated == 0 {
		return fmt.Errorf("no valid secrets provided")
	}

	newContent := parsed.Serialize()
	if !envFile.ContentChanged(newContent) {
		printer.Success("Values already match. No changes made.")
		return nil
	}

	// Create and push snapshot
	msg := fmt.Sprintf("Added %d, updated %d keys directly", added, updated)
	snap := vault.CreateSnapshot(newContent, parsed.KeyCount(), msg)
	envFile.PushSnapshot(snap, cfg.Vault.MaxSnapshots)

	_ = vm.Backup()
	if err := vm.SaveWithLock(v, ident); err != nil {
		return fmt.Errorf("could not save vault: %w", err)
	}

	printer.Successf("Updated %s (%d added, %d updated)",
		tui.StyleFileName.Render(addFile), added, updated)

	return nil
}
