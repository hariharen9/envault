package commands

import (
	"fmt"
	"os"
	"time"

	"github.com/hariharen9/envault/internal/crypto"
	"github.com/hariharen9/envault/internal/env"
	"github.com/hariharen9/envault/internal/identity"
	"github.com/hariharen9/envault/internal/output"
	"github.com/hariharen9/envault/internal/tui"
	"github.com/hariharen9/envault/internal/vault"
	"github.com/spf13/cobra"
)

var pushCmd = &cobra.Command{
	Use:   "push",
	Short: "Encrypt and store .env files from the current directory",
	Long:  "Push .env files from the current directory into the encrypted vault.",
	RunE:  runPush,
}

var (
	pushEnv     string
	pushFiles   string
	pushMessage string
	pushAlias   string
	pushDryRun  bool
	pushForce   bool
)

func init() {
	pushCmd.Flags().StringVar(&pushEnv, "env", "default", "Target environment")
	pushCmd.Flags().StringVar(&pushFiles, "files", "", "Custom file pattern")
	pushCmd.Flags().StringVar(&pushMessage, "message", "", "Snapshot message / label")
	pushCmd.Flags().StringVar(&pushAlias, "alias", "", "Set project alias")
	pushCmd.Flags().BoolVar(&pushDryRun, "dry-run", false, "Show what would be pushed")
	pushCmd.Flags().BoolVar(&pushForce, "force", false, "Push even if unchanged")
}

func runPush(cmd *cobra.Command, args []string) error {
	startTime := time.Now()

	// Get vault path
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

	// Warn about unstable identity
	if !resolution.Stable {
		printer.Warning("Could not auto-detect project identity. Using directory hash.")
		printer.Printf("  Run '%s' to set a stable name.\n\n", tui.StyleAccent.Render("envault alias <name>"))
	}

	// Handle alias flag
	if pushAlias != "" {
		resolution.Name = pushAlias
		resolution.ID = identity.Normalize(pushAlias)
		err := identity.WriteManifest(dir, &identity.Manifest{
			ID:   resolution.ID,
			Name: resolution.Name,
		})
		if err != nil {
			printer.Warningf("Could not write .envault file: %s", err)
		}
	}

	// Scan for .env files
	patterns := cfg.Vault.ScanPatterns
	if pushFiles != "" {
		patterns = []string{pushFiles}
	}

	scanner := env.NewScanner(dir, patterns, cfg.Vault.ExcludePatterns)
	files, err := scanner.Scan()
	if err != nil {
		return err
	}

	if len(files) == 0 {
		printer.Error("No .env files found in current directory.")
		printer.Printf("\n  Looked for: .env, .env.*, .env.local\n\n")
		printer.Printf("  You can specify files explicitly:\n")
		printer.Printf("    %s\n\n", tui.StyleCode.Render("envault push --files \".env.custom\""))
		return fmt.Errorf("no .env files found")
	}

	// Print push header
	fmt.Fprintln(os.Stderr)
	printer.Printf("  %s %s\n", tui.StyleAccent.Render(tui.IconPush+" envault push"), "")
	printer.KeyValue("Project", tui.StyleAccent.Render(resolution.Name)+"  "+tui.StyleMuted.Render("("+resolution.ID+")"))
	printer.KeyValue("Env", tui.StyleEnv.Render(pushEnv))
	fmt.Fprintln(os.Stderr)

	// Show files
	printer.Printf("  Files found:\n")
	for _, f := range files {
		printer.Printf("    %s  %s\n",
			tui.StyleFileName.Render(f.Filename),
			tui.StyleMuted.Render("("+env.FormatSize(f.Size)+")"))
	}
	fmt.Fprintln(os.Stderr)

	if pushDryRun {
		printer.Printf("  %s Dry run — no changes made.\n\n", tui.StyleMuted.Render("(dry-run)"))
		return nil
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

	// Get or create project
	project := v.GetOrCreateProject(resolution.ID, resolution.Name)
	project.UpdatedAt = time.Now().UTC()
	isNewProject := len(project.Environments) == 0

	// Push files
	environment := project.GetEnvironment(pushEnv)
	anyChanged := false

	for _, f := range files {
		envFile := environment.GetFile(f.Filename)
		keyCount := env.CountKeys(f.Content)

		// Check if content changed
		if !pushForce && !envFile.ContentChanged(f.Content) {
			continue
		}

		anyChanged = true
		snap := vault.CreateSnapshot(f.Content, keyCount, pushMessage)
		envFile.PushSnapshot(snap, cfg.Vault.MaxSnapshots)
	}

	if !anyChanged && !pushForce {
		printer.Successf("No changes since last push. %s",
			tui.StyleMuted.Render("(Use --force to push anyway)"))
		fmt.Fprintln(os.Stderr)
		return nil
	}

	// Backup before save
	_ = vm.Backup()

	// Save vault
	if err := vm.SaveWithLock(v, ident); err != nil {
		return fmt.Errorf("could not save vault: %w", err)
	}

	duration := time.Since(startTime)

	// Get latest snapshot ID for display
	snapID := ""
	if len(environment.Files) > 0 {
		if latest := environment.Files[0].LatestSnapshot(); latest != nil {
			snapID = latest.ID
			if len(snapID) > 12 {
				snapID = snapID[:12] + "..."
			}
		}
	}

	printer.Printf("  %d files %s vault  %s\n\n",
		len(files),
		tui.StyleAccent.Render("→"),
		tui.StyleMuted.Render("[snapshot "+snapID+"]"))
	printer.Successf("Pushed in %s", output.FormatDuration(duration))

	if isNewProject {
		fmt.Fprintln(os.Stderr)
		printer.Printf("  %s commit %s to git for stable identity across machines.\n",
			tui.StyleMuted.Render("Tip:"),
			tui.StyleFileName.Render(".envault"))

		// Write .envault file if not exists
		if !identity.ManifestExists(dir) {
			err := identity.WriteManifest(dir, &identity.Manifest{
				ID:   resolution.ID,
				Name: resolution.Name,
			})
			if err == nil {
				printer.Successf("Written .envault file")
			}
		}
	}

	fmt.Fprintln(os.Stderr)

	// JSON output
	if flagJSON {
		result := output.NewJSONResult("push", true)
		result.Project = &output.JSONProject{ID: resolution.ID, Name: resolution.Name}
		result.Environment = pushEnv
		result.SnapshotID = snapID
		result.DurationMs = duration.Milliseconds()
		for _, f := range files {
			result.Files = append(result.Files, output.JSONFile{
				Name:      f.Filename,
				Keys:      env.CountKeys(f.Content),
				SizeBytes: f.Size,
			})
		}
		return output.PrintJSON(result)
	}

	return nil
}
