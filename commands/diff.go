package commands

import (
	"fmt"
	"os"

	"github.com/hariharen9/envault/internal/crypto"
	"github.com/hariharen9/envault/internal/env"
	"github.com/hariharen9/envault/internal/identity"
	"github.com/hariharen9/envault/internal/tui"
	"github.com/hariharen9/envault/internal/vault"
	"github.com/spf13/cobra"
)

var diffCmd = &cobra.Command{
	Use:   "diff",
	Short: "Show diff between local .env files and vault",
	Long:  "Compare local .env files with the latest vault snapshot.",
	RunE:  runDiff,
}

var (
	diffEnv      string
	diffSnapshot string
	diffFile     string
	diffKeysOnly bool
	diffNoRedact bool
)

func init() {
	diffCmd.Flags().StringVar(&diffEnv, "env", "default", "Target environment")
	diffCmd.Flags().StringVar(&diffSnapshot, "snapshot", "", "Diff against a specific snapshot")
	diffCmd.Flags().StringVar(&diffFile, "file", "", "Diff a specific file only")
	diffCmd.Flags().BoolVar(&diffKeysOnly, "keys-only", false, "Show only changed key names")
	diffCmd.Flags().BoolVar(&diffNoRedact, "no-redact", false, "Show actual values")
}

func runDiff(cmd *cobra.Command, args []string) error {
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

	envData, ok := project.Environments[diffEnv]
	if !ok {
		return fmt.Errorf("environment %q not found", diffEnv)
	}

	fmt.Fprintln(os.Stderr)
	printer.Printf("  Diffing: %s / %s\n\n",
		tui.StyleAccent.Render(project.Name),
		tui.StyleEnv.Render(diffEnv))

	anyChanges := false

	for _, envFile := range envData.Files {
		if diffFile != "" && envFile.Filename != diffFile {
			continue
		}

		var snap *vault.Snapshot
		if diffSnapshot != "" {
			snap = envFile.FindSnapshot(diffSnapshot)
		} else {
			snap = envFile.LatestSnapshot()
		}

		if snap == nil {
			continue
		}

		// Read local file
		localPath := fmt.Sprintf("%s/%s", dir, envFile.Filename)
		localData, err := os.ReadFile(localPath)
		if err != nil {
			printer.Printf("  %s  %s\n",
				tui.StyleFileName.Render(envFile.Filename),
				tui.StyleMuted.Render("(not found locally)"))
			continue
		}

		diff := env.Diff(snap.Content, string(localData))

		if !diff.HasChanges() {
			printer.Printf("  %s  %s\n",
				tui.StyleFileName.Render(envFile.Filename),
				tui.StyleMuted.Render("(no changes)"))
			continue
		}

		anyChanges = true
		printer.Printf("  %s  (%d change%s)\n",
			tui.StyleFileName.Render(envFile.Filename),
			diff.TotalChanges(),
			pluralize(diff.TotalChanges()))
		printer.Separator(40)

		// Added keys
		for _, entry := range diff.Added {
			value := env.RedactValue(entry.NewValue)
			if diffNoRedact {
				value = entry.NewValue
			}
			if diffKeysOnly {
				printer.Printf("  %s %s\n",
					tui.StyleDiffAdded.Render("+ "+entry.Key),
					tui.StyleMuted.Render("added"))
			} else {
				printer.Printf("  %s  %s\n",
					tui.StyleDiffAdded.Render("+ "+entry.Key+"="+value),
					tui.StyleMuted.Render("added"))
			}
		}

		// Changed keys
		for _, entry := range diff.Changed {
			value := env.RedactValue(entry.NewValue)
			if diffNoRedact {
				value = entry.NewValue
			}
			hint := ""
			if !diffNoRedact {
				hint = "  " + tui.StyleMuted.Render("(use --no-redact to show)")
			}
			if diffKeysOnly {
				printer.Printf("  %s  %s\n",
					tui.StyleDiffChanged.Render("~ "+entry.Key),
					tui.StyleMuted.Render("changed"))
			} else {
				printer.Printf("  %s%s  %s\n",
					tui.StyleDiffChanged.Render("~ "+entry.Key+"="+value),
					hint,
					tui.StyleMuted.Render("changed"))
			}
		}

		// Removed keys
		for _, entry := range diff.Removed {
			printer.Printf("  %s  %s\n",
				tui.StyleDiffRemoved.Render("- "+entry.Key),
				tui.StyleMuted.Render("removed"))
		}

		fmt.Fprintln(os.Stderr)
	}

	if anyChanges {
		printer.Printf("  Run '%s' to save these changes.\n\n",
			tui.StyleCode.Render("envault push"))
	}

	return nil
}
