package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/hariharen9/envault/internal/crypto"
	"github.com/hariharen9/envault/internal/env"
	"github.com/hariharen9/envault/internal/identity"
	"github.com/hariharen9/envault/internal/output"
	"github.com/hariharen9/envault/internal/tui"
	"github.com/hariharen9/envault/internal/vault"
	"github.com/spf13/cobra"
)

var pullCmd = &cobra.Command{
	Use:   "pull",
	Short: "Restore .env files from the vault",
	Long:  "Pull .env files from the vault into the current directory.",
	RunE:  runPull,
}

var (
	pullEnv       string
	pullSnapshot  string
	pullDryRun    bool
	pullOverwrite bool
	pullMerge     bool
)

func init() {
	pullCmd.Flags().StringVar(&pullEnv, "env", "default", "Target environment")
	pullCmd.Flags().StringVar(&pullSnapshot, "snapshot", "", "Pull a specific snapshot")
	pullCmd.Flags().BoolVar(&pullDryRun, "dry-run", false, "Show what would be written")
	pullCmd.Flags().BoolVar(&pullOverwrite, "overwrite", false, "Overwrite existing files without prompting")
	pullCmd.Flags().BoolVar(&pullMerge, "merge", false, "Merge vault values into existing file")
}

func runPull(cmd *cobra.Command, args []string) error {
	startTime := time.Now()

	vaultPath, err := getVaultPath()
	if err != nil {
		return err
	}

	// Resolve project identity
	dir, err := identity.GetWorkingDir()
	if err != nil {
		return err
	}

	resolver := identity.NewResolver(dir)
	resolution, err := resolver.Resolve()
	if err != nil {
		return fmt.Errorf("could not determine project identity: %w", err)
	}

	// Get identity for decryption
	keychainMgr := crypto.NewKeychainManager(cfg.Auth.CachePassphrase, 0)
	ident, err := crypto.GetIdentityFromConfig(cfg.Auth.Method, cfg.Auth.SSHKey, cfg.Auth.IdentityFile, keychainMgr)
	if err != nil {
		return err
	}

	// Open vault
	vm := vault.NewVaultManager(vaultPath)
	v, err := vm.Open(ident)
	if err != nil {
		return err
	}

	// Find project
	project := v.GetProject(resolution.ID)
	if project == nil {
		printer.ErrorWithHelp(
			fmt.Sprintf("Project %q not found in vault.", resolution.ID),
			"Run 'envault push' first to store this project's .env files.",
		)
		return fmt.Errorf("project not found")
	}

	// Get environment
	environment, ok := project.Environments[pullEnv]
	if !ok {
		printer.ErrorWithHelp(
			fmt.Sprintf("Environment %q not found for project %s.", pullEnv, project.Name),
			fmt.Sprintf("Available environments: %s", listEnvNames(project)),
		)
		return fmt.Errorf("environment not found")
	}

	if len(environment.Files) == 0 {
		printer.Warning("No files stored for this environment.")
		return nil
	}

	// Print pull header
	fmt.Fprintln(os.Stderr)
	printer.Printf("  %s\n", tui.StyleAccent.Render(tui.IconPull+" envault pull"))
	printer.KeyValue("Project", tui.StyleAccent.Render(project.Name)+"  "+tui.StyleMuted.Render("("+project.ID+")"))
	printer.KeyValue("Env", tui.StyleEnv.Render(pullEnv))

	// Determine snapshot to use
	for _, envFile := range environment.Files {
		var snap *vault.Snapshot

		if pullSnapshot != "" {
			snap = envFile.FindSnapshot(pullSnapshot)
			if snap == nil {
				printer.Warningf("Snapshot %s not found for %s, using latest", pullSnapshot, envFile.Filename)
				snap = envFile.LatestSnapshot()
			}
		} else {
			snap = envFile.LatestSnapshot()
		}

		if snap == nil {
			continue
		}

		snapDisplay := snap.ID
		if len(snapDisplay) > 12 {
			snapDisplay = snapDisplay[:12] + "..."
		}
		printer.KeyValue("Snapshot", tui.StyleMuted.Render(snapDisplay+" (pushed "+output.FormatRelativeTime(snap.PushedAt)+")"))
		break
	}

	fmt.Fprintln(os.Stderr)

	if pullDryRun {
		printer.Printf("  Would write:\n")
	} else {
		printer.Printf("  Writing:\n")
	}

	// Write files
	written := 0
	for _, envFile := range environment.Files {
		var snap *vault.Snapshot

		if pullSnapshot != "" {
			snap = envFile.FindSnapshot(pullSnapshot)
			if snap == nil {
				snap = envFile.LatestSnapshot()
			}
		} else {
			snap = envFile.LatestSnapshot()
		}

		if snap == nil {
			continue
		}

		destPath := filepath.Join(dir, envFile.Filename)

		// Check if file exists
		if !pullDryRun && !pullOverwrite {
			if existingData, err := os.ReadFile(destPath); err == nil {
				// File exists — check if different
				existingDiff := env.Diff(snap.Content, string(existingData))
				if existingDiff.HasChanges() {
					if !pullMerge {
						// Show diff and ask
						info, _ := os.Stat(destPath)
						printer.Printf("    %s exists locally and differs from vault.\n",
							tui.StyleFileName.Render(envFile.Filename))
						if info != nil {
							printer.Printf("    Local modified: %s\n",
								tui.StyleMuted.Render(output.FormatRelativeTime(info.ModTime())))
						}
						printer.Printf("    Vault pushed:   %s\n",
							tui.StyleMuted.Render(output.FormatRelativeTime(snap.PushedAt)))

						confirmed, err := tui.RunConfirm("    Overwrite local?", false)
						if err != nil || !confirmed {
							printer.Printf("    %s %s  %s\n",
								tui.StyleFileName.Render(envFile.Filename),
								tui.StyleWarning.Render("skipped"),
								"")
							continue
						}
					} else {
						// Merge mode: vault wins on conflict
						localParsed := env.Parse(string(existingData))
						vaultParsed := env.Parse(snap.Content)

						// Vault values override local
						for _, entry := range vaultParsed.Entries {
							localParsed.Set(entry.Key, entry.Value)
						}

						snap = &vault.Snapshot{Content: localParsed.Serialize()}
					}
				}
			}
		}

		if pullDryRun {
			printer.Printf("    %s  %s\n",
				tui.StyleFileName.Render(envFile.Filename),
				tui.StyleSuccess.Render(tui.IconSuccess))
			continue
		}

		// Write file
		if err := os.WriteFile(destPath, []byte(snap.Content), 0600); err != nil {
			printer.Printf("    %s  %s\n",
				tui.StyleFileName.Render(envFile.Filename),
				tui.StyleError.Render(tui.IconError+" "+err.Error()))
			continue
		}

		printer.Printf("    %s  %s\n",
			tui.StyleFileName.Render(envFile.Filename),
			tui.StyleSuccess.Render(tui.IconSuccess))
		written++
	}

	duration := time.Since(startTime)
	fmt.Fprintln(os.Stderr)

	if pullDryRun {
		printer.Printf("  %s Dry run — no files written.\n\n", tui.StyleMuted.Render("(dry-run)"))
	} else {
		printer.Successf("Pulled in %s", output.FormatDuration(duration))
		fmt.Fprintln(os.Stderr)
	}

	// JSON output
	if flagJSON {
		result := output.NewJSONResult("pull", true)
		result.Project = &output.JSONProject{ID: project.ID, Name: project.Name}
		result.Environment = pullEnv
		result.DurationMs = duration.Milliseconds()
		return output.PrintJSON(result)
	}

	_ = written
	return nil
}

func listEnvNames(project *vault.Project) string {
	names := ""
	for name := range project.Environments {
		if names != "" {
			names += ", "
		}
		names += name
	}
	return names
}
