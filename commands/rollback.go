package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/hariharen9/envault/internal/crypto"
	"github.com/hariharen9/envault/internal/identity"
	"github.com/hariharen9/envault/internal/output"
	"github.com/hariharen9/envault/internal/tui"
	"github.com/hariharen9/envault/internal/vault"
	"github.com/spf13/cobra"
)

var rollbackCmd = &cobra.Command{
	Use:   "rollback [snapshot-id]",
	Short: "Restore .env files from a previous snapshot",
	Long:  "Roll back to a previous snapshot of your .env files.",
	RunE:  runRollback,
}

var (
	rollbackEnv    string
	rollbackFile   string
	rollbackDryRun bool
)

func init() {
	rollbackCmd.Flags().StringVar(&rollbackEnv, "env", "default", "Target environment")
	rollbackCmd.Flags().StringVar(&rollbackFile, "file", "", "Rollback specific file only")
	rollbackCmd.Flags().BoolVar(&rollbackDryRun, "dry-run", false, "Show what would change")
}

func runRollback(cmd *cobra.Command, args []string) error {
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

	project := v.GetProject(resolution.ID)
	if project == nil {
		return fmt.Errorf("project %q not found in vault", resolution.ID)
	}

	envData, ok := project.Environments[rollbackEnv]
	if !ok {
		return fmt.Errorf("environment %q not found", rollbackEnv)
	}

	// Get snapshot ID from args or interactive selection
	snapshotID := ""
	if len(args) > 0 {
		snapshotID = args[0]
	} else {
		// Interactive: let user choose a snapshot
		items := []tui.SelectItem{}
		for _, envFile := range envData.Files {
			if rollbackFile != "" && envFile.Filename != rollbackFile {
				continue
			}
			for i, snap := range envFile.Snapshots {
				id := snap.ID
				if len(id) > 14 {
					id = id[:14] + "..."
				}
				label := fmt.Sprintf("%s  %s", id, snap.PushedAt.Format("2006-01-02 15:04"))
				desc := fmt.Sprintf("%d keys", snap.KeyCount)
				if i == 0 {
					desc += " (current)"
				}
				if snap.Message != "" {
					desc += "  \"" + snap.Message + "\""
				}
				items = append(items, tui.SelectItem{
					Label:       label,
					Description: desc,
					Value:       snap.ID,
				})
			}
			break // Only show snapshots for the first file
		}

		if len(items) == 0 {
			return fmt.Errorf("no snapshots available")
		}

		fmt.Fprintln(os.Stderr)
		selected, err := tui.RunSelect("Select snapshot to restore:", items)
		if err != nil || selected == nil {
			return fmt.Errorf("cancelled")
		}
		snapshotID = selected.Value
	}

	// Find and apply the snapshot
	for _, envFile := range envData.Files {
		if rollbackFile != "" && envFile.Filename != rollbackFile {
			continue
		}

		snap := envFile.FindSnapshot(snapshotID)
		if snap == nil {
			continue
		}

		destPath := filepath.Join(dir, envFile.Filename)

		if rollbackDryRun {
			printer.Printf("  Would write %s from snapshot %s\n",
				tui.StyleFileName.Render(envFile.Filename),
				tui.StyleMuted.Render(output.FormatRelativeTime(snap.PushedAt)))
			continue
		}

		if err := os.WriteFile(destPath, []byte(snap.Content), 0600); err != nil {
			printer.Errorf("Could not write %s: %s", envFile.Filename, err)
			continue
		}

		printer.Successf("Restored %s from snapshot %s",
			tui.StyleFileName.Render(envFile.Filename),
			tui.StyleMuted.Render(output.FormatRelativeTime(snap.PushedAt)))
	}

	fmt.Fprintln(os.Stderr)
	return nil
}
