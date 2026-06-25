package commands

import (
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/hariharen9/envault/internal/crypto"
	"github.com/hariharen9/envault/internal/identity"
	"github.com/hariharen9/envault/internal/output"
	"github.com/hariharen9/envault/internal/tui"
	"github.com/hariharen9/envault/internal/vault"
	"github.com/spf13/cobra"
)

var tagCmd = &cobra.Command{
	Use:   "tag",
	Short: "Manage snapshot tags",
	Long:  "Apply tags to snapshots or list existing tags.",
}

var tagSetCmd = &cobra.Command{
	Use:   "set <snapshot-id> <tag-name>",
	Short: "Tag a specific snapshot",
	Args:  cobra.ExactArgs(2),
	RunE:  runTagSet,
}

var tagListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tagged snapshots",
	RunE:  runTagList,
}

var tagEnv string

func init() {
	tagCmd.AddCommand(tagSetCmd, tagListCmd)
	tagCmd.PersistentFlags().StringVar(&tagEnv, "env", "default", "Target environment")
}

func runTagSet(cmd *cobra.Command, args []string) error {
	snapshotID := args[0]
	tagName := args[1]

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

	project := v.GetProject(resolution.ID)
	if project == nil {
		return fmt.Errorf("project not found")
	}

	envData, ok := project.Environments[tagEnv]
	if !ok {
		return fmt.Errorf("environment %q not found", tagEnv)
	}

	found := false
	for _, envFile := range envData.Files {
		snap := envFile.FindSnapshot(snapshotID)
		if snap != nil {
			// In our schema, tags are on the project level for easy lookup,
			// or we append it to the message. The spec says "envault tag <snapshot> <name>".
			// Since our Snapshot struct doesn't have a Tags array, we'll prefix the message.
			snap.Message = fmt.Sprintf("[%s] %s", tagName, snap.Message)
			
			// Also add to project tags
			project.Tags = append(project.Tags, tagName)
			found = true
		}
	}

	if !found {
		return fmt.Errorf("snapshot %s not found", snapshotID)
	}

	project.UpdatedAt = time.Now().UTC()
	
	_ = vm.Backup()
	if err := vm.SaveWithLock(v, ident); err != nil {
		return err
	}

	printer.Successf("Tagged snapshot %s as %s",
		tui.StyleMuted.Render(snapshotID[:8]),
		tui.StyleAccent.Render(tagName))
	
	return nil
}

func runTagList(cmd *cobra.Command, args []string) error {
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

	type tagEntry struct {
		project  string
		env      string
		file     string
		tag      string
		snapshot string
		date     time.Time
	}

	var entries []tagEntry

	for _, p := range v.Projects {
		for envName, envData := range p.Environments {
			for _, f := range envData.Files {
				for _, snap := range f.Snapshots {
					// Hacky tag detection based on how runTagSet adds it
					if len(snap.Message) > 0 && snap.Message[0] == '[' {
						idx := 1
						for idx < len(snap.Message) && snap.Message[idx] != ']' {
							idx++
						}
						if idx < len(snap.Message) {
							tag := snap.Message[1:idx]
							entries = append(entries, tagEntry{
								project:  p.Name,
								env:      envName,
								file:     f.Filename,
								tag:      tag,
								snapshot: snap.ID,
								date:     snap.PushedAt,
							})
						}
					}
				}
			}
		}
	}

	if len(entries) == 0 {
		printer.Warning("No tagged snapshots found.")
		return nil
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].date.After(entries[j].date)
	})

	fmt.Fprintln(os.Stderr)
	table := tui.NewTable([]tui.Column{
		{Title: "TAG", Width: 15},
		{Title: "PROJECT", Width: 20},
		{Title: "ENV", Width: 10},
		{Title: "SNAPSHOT", Width: 10},
		{Title: "DATE", Width: 15},
	})

	for _, e := range entries {
		id := e.snapshot
		if len(id) > 8 {
			id = id[:8]
		}
		table.AddRow(
			tui.StyleAccent.Render(e.tag),
			e.project,
			tui.StyleEnv.Render(e.env),
			tui.StyleMuted.Render(id),
			output.FormatRelativeTime(e.date),
		)
	}

	fmt.Fprint(os.Stderr, table.Render())
	fmt.Fprintln(os.Stderr)

	return nil
}
