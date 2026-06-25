package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hariharen9/envault/internal/crypto"
	"github.com/hariharen9/envault/internal/output"
	"github.com/hariharen9/envault/internal/tui"
	"github.com/hariharen9/envault/internal/vault"
	"github.com/spf13/cobra"
)

var restoreCmd = &cobra.Command{
	Use:   "restore",
	Short: "Restore all projects at once — the hero command",
	Long:  "Restore .env files for all projects found on this machine.",
	RunE:  runRestore,
}

var (
	restoreAll    bool
	restoreInto   string
	restoreEnv    string
	restoreDryRun bool
)

func init() {
	restoreCmd.Flags().BoolVar(&restoreAll, "all", false, "Restore all projects without prompting")
	restoreCmd.Flags().StringVar(&restoreInto, "into", "", "Restore into a specific directory")
	restoreCmd.Flags().StringVar(&restoreEnv, "env", "", "Only restore a specific environment")
	restoreCmd.Flags().BoolVar(&restoreDryRun, "dry-run", false, "Show what would be restored")
}

func runRestore(cmd *cobra.Command, args []string) error {
	startTime := time.Now()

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

	fmt.Fprintln(os.Stderr)
	printer.Printf("  %s — %d project%s in vault\n\n",
		tui.StyleAccent.Render("envault restore"),
		len(projects),
		pluralize(len(projects)))

	if len(projects) == 0 {
		printer.Warning("No projects in vault. Push some projects first.")
		return nil
	}

	printer.Printf("  Scanning for projects on this machine...\n\n")

	// Scan home directory for matching projects
	home, _ := os.UserHomeDir()
	scanDir := home
	if restoreInto != "" {
		scanDir = restoreInto
	}

	type matchedProject struct {
		project  *vault.Project
		path     string
		status   string
		envFiles []string
		skip     bool
	}

	matches := make([]*matchedProject, 0)

	for _, project := range projects {
		match := &matchedProject{project: project}

		// Try to find the project on disk
		found := findProjectOnDisk(scanDir, project)
		if found != "" {
			match.path = found

			// Check if .env files exist
			envName := "default"
			if restoreEnv != "" {
				envName = restoreEnv
			}

			envData, ok := project.Environments[envName]
			if !ok {
				match.status = "no environment: " + envName
				match.skip = true
			} else {
				hasExisting := false
				for _, f := range envData.Files {
					match.envFiles = append(match.envFiles, f.Filename)
					localPath := filepath.Join(found, f.Filename)
					if _, err := os.Stat(localPath); err == nil {
						hasExisting = true
					}
				}

				if hasExisting {
					match.status = tui.StyleSuccess.Render(tui.IconSuccess) + " found, .env exists"
				} else {
					match.status = tui.StyleSuccess.Render(tui.IconSuccess) + " found, .env missing"
				}
			}
		} else {
			match.status = tui.StyleMuted.Render("— not found on this machine")
			match.skip = true
		}

		matches = append(matches, match)
	}

	// Show results table
	table := tui.NewTable([]tui.Column{
		{Title: "PROJECT", Width: 18},
		{Title: "LOCATION", Width: 35},
		{Title: "STATUS", Width: 30},
	})

	restoreCount := 0
	for _, m := range matches {
		location := m.path
		if location == "" {
			location = "(not found on this machine)"
		} else {
			// Shorten path for display
			rel, err := filepath.Rel(home, location)
			if err == nil {
				location = "~/" + rel
			}
		}

		table.AddRow(
			tui.StyleAccent.Render(m.project.Name),
			tui.StyleMuted.Render(location),
			m.status,
		)
		if !m.skip {
			restoreCount++
		}
	}

	fmt.Fprint(os.Stderr, table.Render())
	fmt.Fprintln(os.Stderr)

	if restoreCount == 0 {
		printer.Warning("No projects found on this machine to restore.")
		return nil
	}

	if restoreDryRun {
		printer.Printf("  %s Would restore %d project%s.\n\n",
			tui.StyleMuted.Render("(dry-run)"),
			restoreCount,
			pluralize(restoreCount))
		return nil
	}

	// Confirm
	if !restoreAll {
		confirmed, err := tui.RunConfirm(
			fmt.Sprintf("Restore %d project%s?", restoreCount, pluralize(restoreCount)),
			true,
		)
		if err != nil || !confirmed {
			printer.Info("Aborted.")
			return nil
		}
	}

	fmt.Fprintln(os.Stderr)
	printer.Printf("  Restoring...\n")

	restored := 0
	for _, m := range matches {
		if m.skip || m.path == "" {
			continue
		}

		envName := "default"
		if restoreEnv != "" {
			envName = restoreEnv
		}

		envData, ok := m.project.Environments[envName]
		if !ok {
			continue
		}

		var fileNames []string
		for _, f := range envData.Files {
			snap := f.LatestSnapshot()
			if snap == nil {
				continue
			}

			destPath := filepath.Join(m.path, f.Filename)
			if err := os.WriteFile(destPath, []byte(snap.Content), 0600); err != nil {
				printer.Errorf("  Could not write %s: %s", f.Filename, err)
				continue
			}
			fileNames = append(fileNames, f.Filename)
		}

		printer.Printf("  %s %-18s %s\n",
			tui.StyleSuccess.Render(tui.IconSuccess),
			tui.StyleAccent.Render(m.project.Name),
			tui.StyleMuted.Render(strings.Join(fileNames, ", ")))
		restored++
	}

	duration := time.Since(startTime)
	fmt.Fprintln(os.Stderr)
	printer.Printf("  Done. %d project%s restored in %s.\n\n",
		restored,
		pluralize(restored),
		output.FormatDuration(duration))

	return nil
}

// findProjectOnDisk searches for a project directory on disk.
func findProjectOnDisk(baseDir string, project *vault.Project) string {
	// Strategy 1: Check common project directories
	commonDirs := []string{
		"projects",
		"dev",
		"code",
		"src",
		"repos",
		"workspace",
		"work",
		"github",
		"git",
		"",
	}

	// Extract the expected directory name from the project ID
	projectDir := extractProjectDirName(project.ID)

	for _, subDir := range commonDirs {
		searchPath := filepath.Join(baseDir, subDir, projectDir)
		if info, err := os.Stat(searchPath); err == nil && info.IsDir() {
			return searchPath
		}
	}

	// Strategy 2: Walk one level deep in common directories
	for _, subDir := range commonDirs {
		searchBase := filepath.Join(baseDir, subDir)
		if _, err := os.Stat(searchBase); os.IsNotExist(err) {
			continue
		}

		entries, err := os.ReadDir(searchBase)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			candidatePath := filepath.Join(searchBase, entry.Name())

			// Check for .envault file
			envaultPath := filepath.Join(candidatePath, ".envault")
			if data, err := os.ReadFile(envaultPath); err == nil {
				if strings.Contains(string(data), project.ID) {
					return candidatePath
				}
			}

			// Check directory name match
			if strings.EqualFold(entry.Name(), projectDir) {
				return candidatePath
			}
		}
	}

	return ""
}

// extractProjectDirName extracts a directory name from a project ID.
func extractProjectDirName(id string) string {
	// Strip prefixes
	for _, prefix := range []string{"npm:", "go:", "cargo:", "python:", "dir:"} {
		id = strings.TrimPrefix(id, prefix)
	}

	// Get the last segment
	parts := strings.Split(id, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return id
}
