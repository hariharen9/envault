package commands

import (
	"fmt"
	"os"

	"github.com/hariharen9/envault/internal/crypto"
	"github.com/hariharen9/envault/internal/identity"
	"github.com/hariharen9/envault/internal/tui"
	"github.com/hariharen9/envault/internal/vault"
	"github.com/spf13/cobra"
)

var historyCmd = &cobra.Command{
	Use:   "history",
	Short: "Show snapshot history for the current project",
	Long:  "Display the history of all snapshots for the current project.",
	RunE:  runHistory,
}

var (
	historyEnv   string
	historyFile  string
	historyLimit int
)

func init() {
	historyCmd.Flags().StringVar(&historyEnv, "env", "default", "Target environment")
	historyCmd.Flags().StringVar(&historyFile, "file", "", "Show history for specific file")
	historyCmd.Flags().IntVar(&historyLimit, "limit", 10, "Number of snapshots to show")
}

func runHistory(cmd *cobra.Command, args []string) error {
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

	envData, ok := project.Environments[historyEnv]
	if !ok {
		return fmt.Errorf("environment %q not found", historyEnv)
	}

	fmt.Fprintln(os.Stderr)

	for _, envFile := range envData.Files {
		if historyFile != "" && envFile.Filename != historyFile {
			continue
		}

		printer.Printf("  History: %s / %s / %s\n\n",
			tui.StyleAccent.Render(project.Name),
			tui.StyleEnv.Render(historyEnv),
			tui.StyleFileName.Render(envFile.Filename))

		table := tui.NewTable([]tui.Column{
			{Title: "ID", Width: 16},
			{Title: "PUSHED AT", Width: 20},
			{Title: "MACHINE", Width: 22},
			{Title: "KEYS", Width: 5},
			{Title: "MESSAGE", Width: 20},
		})

		shown := 0
		for _, snap := range envFile.Snapshots {
			if shown >= historyLimit {
				break
			}

			id := snap.ID
			if len(id) > 14 {
				id = id[:14] + "..."
			}

			msg := snap.Message
			if msg == "" {
				msg = "—"
			}

			table.AddRow(
				tui.StyleMuted.Render(id),
				tui.StyleTimestamp.Render(snap.PushedAt.Format("2006-01-02 15:04")),
				tui.StyleMuted.Render(snap.PushedBy),
				fmt.Sprintf("%d", snap.KeyCount),
				msg,
			)
			shown++
		}

		fmt.Fprint(os.Stderr, table.Render())
		fmt.Fprintln(os.Stderr)
	}

	printer.Printf("  Use '%s' to restore a previous version.\n\n",
		tui.StyleCode.Render("envault rollback <snapshot-id>"))

	return nil
}
