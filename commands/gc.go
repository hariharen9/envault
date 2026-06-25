package commands

import (
	"fmt"
	"os"
	"time"

	"github.com/hariharen9/envault/internal/crypto"
	"github.com/hariharen9/envault/internal/output"
	"github.com/hariharen9/envault/internal/tui"
	"github.com/hariharen9/envault/internal/vault"
	"github.com/spf13/cobra"
)

var gcCmd = &cobra.Command{
	Use:   "gc",
	Short: "Prune old snapshots to save space",
	Long:  "Removes old snapshots beyond the configured limit (max_snapshots).",
	RunE:  runGC,
}

var gcDryRun bool

func init() {
	gcCmd.Flags().BoolVar(&gcDryRun, "dry-run", false, "Show what would be removed")
}

func runGC(cmd *cobra.Command, args []string) error {
	vaultPath, err := getVaultPath()
	if err != nil {
		return err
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

	printer.Printf("\n  %s Garbage Collection\n", tui.StyleAccent.Render("envault"))
	printer.Printf("  Keeping latest %d snapshots per file.\n\n", cfg.Vault.MaxSnapshots)

	totalPruned := 0
	startTime := time.Now()

	for _, p := range v.Projects {
		for envName, envData := range p.Environments {
			for _, f := range envData.Files {
				if len(f.Snapshots) <= cfg.Vault.MaxSnapshots {
					continue
				}

				// Calculate how many to remove
				toRemove := len(f.Snapshots) - cfg.Vault.MaxSnapshots
				totalPruned += toRemove

				printer.Printf("  %s / %s / %s  %s\n",
					tui.StyleAccent.Render(p.Name),
					tui.StyleEnv.Render(envName),
					tui.StyleFileName.Render(f.Filename),
					tui.StyleMuted.Render(fmt.Sprintf("(-%d snapshots)", toRemove)))

				if !gcDryRun {
					// Slice off the oldest snapshots (they are at the end of the slice)
					f.Snapshots = f.Snapshots[:cfg.Vault.MaxSnapshots]
				}
			}
		}
	}

	fmt.Fprintln(os.Stderr)

	if totalPruned == 0 {
		printer.Success("Vault is already clean. No snapshots to prune.")
		return nil
	}

	if gcDryRun {
		printer.Printf("  %s Would prune %d snapshots.\n\n",
			tui.StyleMuted.Render("(dry-run)"),
			totalPruned)
		return nil
	}

	_ = vm.Backup()
	if err := vm.SaveWithLock(v, ident); err != nil {
		return fmt.Errorf("could not save vault: %w", err)
	}

	duration := time.Since(startTime)
	printer.Successf("Pruned %d snapshots in %s.", totalPruned, output.FormatDuration(duration))
	
	// Show new size
	info, _ := os.Stat(vaultPath)
	if info != nil {
		printer.Printf("  New vault size: %s\n\n", tui.StyleMuted.Render(formatFileSize(info.Size())))
	}

	return nil
}
