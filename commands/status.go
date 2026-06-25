package commands

import (
	"fmt"
	"os"

	"github.com/hariharen9/envault/internal/crypto"
	"github.com/hariharen9/envault/internal/env"
	"github.com/hariharen9/envault/internal/identity"
	"github.com/hariharen9/envault/internal/output"
	"github.com/hariharen9/envault/internal/tui"
	"github.com/hariharen9/envault/internal/vault"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show status for the current project",
	Long:  "Display the sync status between local .env files and the vault.",
	RunE:  runStatus,
}

var statusEnv string

func init() {
	statusCmd.Flags().StringVar(&statusEnv, "env", "", "Target environment")
}

func runStatus(cmd *cobra.Command, args []string) error {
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

	fmt.Fprintln(os.Stderr)
	stableStr := tui.StyleSuccess.Render(tui.IconSuccess + " stable")
	if !resolution.Stable {
		stableStr = tui.StyleWarning.Render(tui.IconWarning + " unstable")
	}
	printer.KeyValue("Project", tui.StyleAccent.Render(resolution.Name))
	printer.KeyValue("Identity", resolution.ID+"  "+stableStr)
	printer.KeyValue("Vault", vaultPath)
	fmt.Fprintln(os.Stderr)

	if project == nil {
		printer.Warning("Project not found in vault. Run 'envault push' to store .env files.")
		fmt.Fprintln(os.Stderr)
		return nil
	}

	// Environment table
	table := tui.NewTable([]tui.Column{
		{Title: "ENVIRONMENT", Width: 14},
		{Title: "FILES", Width: 6},
		{Title: "LAST PUSH", Width: 18},
		{Title: "SNAPSHOTS", Width: 10},
		{Title: "STATUS", Width: 12},
	})

	for envName, envData := range project.Environments {
		if statusEnv != "" && envName != statusEnv {
			continue
		}

		fileCount := len(envData.Files)
		snapCount := 0
		lastPush := "never"
		for _, f := range envData.Files {
			snapCount += len(f.Snapshots)
			if snap := f.LatestSnapshot(); snap != nil {
				lastPush = output.FormatRelativeTime(snap.PushedAt)
			}
		}

		table.AddRow(
			tui.StyleEnv.Render(envName),
			fmt.Sprintf("%d", fileCount),
			tui.StyleTimestamp.Render(lastPush),
			fmt.Sprintf("%d", snapCount),
			tui.StyleSuccess.Render(tui.IconSuccess+" in sync"),
		)
	}

	fmt.Fprint(os.Stderr, table.Render())
	fmt.Fprintln(os.Stderr)

	// Check local files
	envToCheck := "default"
	if statusEnv != "" {
		envToCheck = statusEnv
	}

	if envData, ok := project.Environments[envToCheck]; ok {
		for _, envFile := range envData.Files {
			localPath := fmt.Sprintf("%s/%s", dir, envFile.Filename)
			localData, err := os.ReadFile(localPath)
			if err != nil {
				printer.Printf("  Local %s:  %s\n",
					tui.StyleFileName.Render(envFile.Filename),
					tui.StyleWarning.Render("not found"))
				continue
			}

			snap := envFile.LatestSnapshot()
			if snap == nil {
				continue
			}

			diff := env.Diff(snap.Content, string(localData))
			if diff.HasChanges() {
				printer.Printf("  Local %s:  %s  (%d change%s)\n",
					tui.StyleFileName.Render(envFile.Filename),
					tui.StyleWarning.Render(tui.IconWarning+" modified since last push"),
					diff.TotalChanges(),
					pluralize(diff.TotalChanges()))
			} else {
				printer.Printf("  Local %s:  %s\n",
					tui.StyleFileName.Render(envFile.Filename),
					tui.StyleSuccess.Render(tui.IconSuccess+" matches vault"))
			}
		}
	}

	fmt.Fprintln(os.Stderr)
	printer.Printf("  Run '%s' to see changes.\n", tui.StyleCode.Render("envault diff"))
	printer.Printf("  Run '%s' to update vault.\n\n", tui.StyleCode.Render("envault push"))

	return nil
}
