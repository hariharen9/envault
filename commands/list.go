package commands

import (
	"fmt"
	"os"
	"sort"

	"github.com/hariharen9/envault/internal/crypto"
	"github.com/hariharen9/envault/internal/env"
	"github.com/hariharen9/envault/internal/output"
	"github.com/hariharen9/envault/internal/tui"
	"github.com/hariharen9/envault/internal/vault"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "Show all vaulted projects",
	Long:    "List all projects stored in the vault with their environments and status.",
	RunE:    runList,
}

var (
	listEnv string
	listTag string
)

func init() {
	listCmd.Flags().StringVar(&listEnv, "env", "", "Filter by environment")
	listCmd.Flags().StringVar(&listTag, "tag", "", "Filter by tag")
}

func runList(cmd *cobra.Command, args []string) error {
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

	projects := v.ListProjects()

	// Filter by tag
	if listTag != "" {
		filtered := make([]*vault.Project, 0)
		for _, p := range projects {
			if p.HasTag(listTag) {
				filtered = append(filtered, p)
			}
		}
		projects = filtered
	}

	// Sort by last push time (newest first)
	sort.Slice(projects, func(i, j int) bool {
		return projects[i].LatestPushTime().After(projects[j].LatestPushTime())
	})

	if len(projects) == 0 {
		printer.Printf("\n  %s No projects in vault.\n\n", tui.StyleMuted.Render(tui.IconVault))
		printer.Printf("  Run %s in a project directory to get started.\n\n",
			tui.StyleAccent.Render("envault push"))
		return nil
	}

	// Header
	fmt.Fprintln(os.Stderr)
	printer.Printf("  %s — %d project%s\n\n",
		tui.StyleAccent.Render("envault"),
		len(projects),
		pluralize(len(projects)))

	// Table
	table := tui.NewTable([]tui.Column{
		{Title: "PROJECT", Width: 28},
		{Title: "ENV", Width: 10},
		{Title: "FILES", Width: 6},
		{Title: "LAST PUSH", Width: 18},
		{Title: "SIZE", Width: 10},
	})

	for _, p := range projects {
		// Sort environments
		envNames := make([]string, 0, len(p.Environments))
		for name := range p.Environments {
			if listEnv != "" && name != listEnv {
				continue
			}
			envNames = append(envNames, name)
		}
		sort.Strings(envNames)

		for i, envName := range envNames {
			envData := p.Environments[envName]
			fileCount := len(envData.Files)

			// Latest push time for this env
			var lastPush string
			for _, f := range envData.Files {
				if snap := f.LatestSnapshot(); snap != nil {
					lastPush = output.FormatRelativeTime(snap.PushedAt)
					break
				}
			}
			if lastPush == "" {
				lastPush = "never pushed"
			}

			size := env.FormatSize(p.TotalSize(envName))

			if i == 0 {
				// First row: show project name
				table.AddRow(
					tui.StyleAccent.Render(p.Name),
					tui.StyleEnv.Render(envName),
					fmt.Sprintf("%d", fileCount),
					tui.StyleTimestamp.Render(lastPush),
					tui.StyleMuted.Render(size),
				)
				// Show identity below project name
				idDisplay := p.ID
				marker := ""
				if isUnstableID(p.ID) {
					marker = "  " + tui.StyleWarning.Render(tui.IconWarning+" no git identity")
				}
				table.AddRow(
					tui.StyleFaint.Render(tui.IconTreeBranch+" "+idDisplay)+marker,
					"", "", "", "",
				)
			} else {
				// Additional environments: indent
				table.AddRow(
					"",
					tui.StyleEnv.Render(envName),
					fmt.Sprintf("%d", fileCount),
					tui.StyleTimestamp.Render(lastPush),
					tui.StyleMuted.Render(size),
				)
			}
		}
	}

	fmt.Fprint(os.Stderr, table.Render())

	// Footer
	vaultInfo, _ := os.Stat(vaultPath)
	vaultSize := ""
	if vaultInfo != nil {
		vaultSize = env.FormatSize(vaultInfo.Size())
	}

	fmt.Fprintln(os.Stderr)
	printer.Printf("  Vault size: %s (encrypted)\n\n",
		tui.StyleMuted.Render(vaultSize))

	return nil
}

func isUnstableID(id string) bool {
	return len(id) > 4 && id[:4] == "dir:"
}

func pluralize(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
