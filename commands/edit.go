package commands

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/hariharen9/envault/internal/crypto"
	"github.com/hariharen9/envault/internal/env"
	"github.com/hariharen9/envault/internal/identity"
	"github.com/hariharen9/envault/internal/tui"
	"github.com/hariharen9/envault/internal/vault"
	"github.com/spf13/cobra"
)

var editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit a vaulted .env file directly",
	Long:  "Opens the requested vault file in your $EDITOR and saves changes back to the vault.",
	RunE:  runEdit,
}

var (
	editEnv  string
	editFile string
)

func init() {
	editCmd.Flags().StringVar(&editEnv, "env", "default", "Target environment")
	editCmd.Flags().StringVar(&editFile, "file", ".env", "File to edit")
}

func runEdit(cmd *cobra.Command, args []string) error {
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
	environment := project.GetEnvironment(editEnv)
	envFile := environment.GetFile(editFile)

	var content string
	if snap := envFile.LatestSnapshot(); snap != nil {
		content = snap.Content
	} else {
		// Populate with comments for new file
		content = fmt.Sprintf("# envault: %s / %s / %s\n", project.Name, editEnv, editFile)
	}

	// Create temporary file
	tmpFile, err := os.CreateTemp("", "envault-*.env")
	if err != nil {
		return fmt.Errorf("could not create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	if _, err := tmpFile.WriteString(content); err != nil {
		tmpFile.Close()
		return err
	}
	tmpFile.Close()

	// Get editor
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vim"
		if os.Getenv("OS") == "Windows_NT" {
			editor = "notepad"
		}
	}

	// Launch editor
	c := exec.Command(editor, tmpPath)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr

	printer.Printf("\n  %s Waiting for %s...\n",
		tui.StyleAccent.Render("→"),
		tui.StyleMuted.Render(filepath.Base(editor)))

	if err := c.Run(); err != nil {
		return fmt.Errorf("editor exited with error: %w", err)
	}

	// Read edited content
	newContentBytes, err := os.ReadFile(tmpPath)
	if err != nil {
		return fmt.Errorf("could not read edited file: %w", err)
	}
	newContent := string(newContentBytes)

	// Check if changed
	if !envFile.ContentChanged(newContent) {
		printer.Success("No changes made.")
		return nil
	}

	// Zero out file
	empty := make([]byte, len(newContentBytes))
	_ = os.WriteFile(tmpPath, empty, 0600)

	// Save snapshot
	keyCount := env.CountKeys(newContent)
	snap := vault.CreateSnapshot(newContent, keyCount, "Edited via "+filepath.Base(editor))
	envFile.PushSnapshot(snap, cfg.Vault.MaxSnapshots)

	_ = vm.Backup()
	if err := vm.SaveWithLock(v, ident); err != nil {
		return fmt.Errorf("could not save vault: %w", err)
	}

	fmt.Fprintln(os.Stderr)
	printer.Successf("Saved changes to %s", tui.StyleFileName.Render(editFile))

	return nil
}
