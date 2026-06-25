package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/hariharen9/envault/internal/crypto"
	"github.com/hariharen9/envault/internal/env"
	"github.com/hariharen9/envault/internal/identity"
	"github.com/hariharen9/envault/internal/tui"
	"github.com/hariharen9/envault/internal/vault"
	"github.com/spf13/cobra"
)

var importCmd = &cobra.Command{
	Use:   "import <file>",
	Short: "Import a .env file directly into the vault",
	Long:  "Import an existing .env file into the vault without storing it locally.",
	RunE:  runImport,
	Args:  cobra.ExactArgs(1),
}

var importEnv string

func init() {
	importCmd.Flags().StringVar(&importEnv, "env", "default", "Target environment")
}

func runImport(cmd *cobra.Command, args []string) error {
	filePath := args[0]
	
	// Read the file to import
	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("could not read file %s: %w", filePath, err)
	}
	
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
	environment := project.GetEnvironment(importEnv)
	
	filename := filepath.Base(filePath)
	envFile := environment.GetFile(filename)
	
	stringContent := string(content)
	keyCount := env.CountKeys(stringContent)

	if envFile.ContentChanged(stringContent) {
		snap := vault.CreateSnapshot(stringContent, keyCount, "Imported from "+filename)
		envFile.PushSnapshot(snap, cfg.Vault.MaxSnapshots)
		
		_ = vm.Backup()
		if err := vm.SaveWithLock(v, ident); err != nil {
			return fmt.Errorf("could not save vault: %w", err)
		}
		
		printer.Successf("Imported %s into vault as %s / %s",
			tui.StyleFileName.Render(filename),
			tui.StyleAccent.Render(project.Name),
			tui.StyleEnv.Render(importEnv))
	} else {
		printer.Success("Vault already contains identical content. No changes made.")
	}

	return nil
}
