package commands

import (
	"fmt"
	"os"
	"time"

	cfgPkg "github.com/hariharen9/envault/internal/config"
	"github.com/hariharen9/envault/internal/crypto"
	"github.com/hariharen9/envault/internal/output"
	intsync "github.com/hariharen9/envault/internal/sync"
	"github.com/hariharen9/envault/internal/tui"
	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync <subcommand>",
	Short: "Manage sync with a remote backend",
	Long:  "Push and pull your vault to/from a remote backend for backup.",
}

var syncSetupCmd = &cobra.Command{
	Use:   "setup",
	Short: "Configure a sync backend",
	RunE:  runSyncSetup,
}

var syncPushCmd = &cobra.Command{
	Use:   "push",
	Short: "Push vault to remote",
	RunE:  runSyncPush,
}

var syncPullCmd = &cobra.Command{
	Use:   "pull",
	Short: "Pull vault from remote",
	RunE:  runSyncPull,
}

var syncStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show sync status",
	RunE:  runSyncStatus,
}

var syncRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove sync configuration",
	RunE:  runSyncRemove,
}

func init() {
	syncCmd.AddCommand(syncSetupCmd, syncPushCmd, syncPullCmd, syncStatusCmd, syncRemoveCmd)
}

func runSyncSetup(cmd *cobra.Command, args []string) error {
	fmt.Fprintln(os.Stderr)

	selected, err := tui.RunSelect("Choose sync backend:", []tui.SelectItem{
		{Label: "Private Git repository", Description: "recommended", Value: "git"},
		{Label: "Custom path", Description: "USB drive, NAS, any local path", Value: "local"},
	})
	if err != nil || selected == nil {
		return fmt.Errorf("cancelled")
	}

	switch selected.Value {
	case "git":
		repoURL, err := tui.RunInput("Repository URL:", "https://github.com/user/envault-sync")
		if err != nil {
			return err
		}

		cfg.Sync.Backend = "git"
		cfg.Sync.Repo = repoURL

		configPath, _ := getConfigPath()
		if err := saveConfig(configPath); err != nil {
			return err
		}

		printer.Successf("Sync configured: git → %s", repoURL)
		printer.Printf("  Run '%s' to upload your vault.\n\n",
			tui.StyleCode.Render("envault sync push"))

	case "local":
		path, err := tui.RunInput("Sync path:", "/Volumes/MyUSB/envault/vault.age")
		if err != nil {
			return err
		}

		cfg.Sync.Backend = "local"
		cfg.Sync.LocalPath = path

		configPath, _ := getConfigPath()
		if err := saveConfig(configPath); err != nil {
			return err
		}

		printer.Successf("Sync configured: local → %s", path)
		printer.Printf("  Run '%s' to upload your vault.\n\n",
			tui.StyleCode.Render("envault sync push"))
	}

	return nil
}

func runSyncPush(cmd *cobra.Command, args []string) error {
	startTime := time.Now()

	backend, err := getSyncBackend()
	if err != nil {
		return err
	}

	vaultPath, err := getVaultPath()
	if err != nil {
		return err
	}

	printer.Printf("\n  %s Syncing vault to remote...\n\n",
		tui.StyleAccent.Render(tui.IconPush))

	if err := backend.Push(vaultPath); err != nil {
		return fmt.Errorf("sync push failed: %w", err)
	}

	duration := time.Since(startTime)

	vaultInfo, _ := os.Stat(vaultPath)
	sizeStr := ""
	if vaultInfo != nil {
		sizeStr = fmt.Sprintf("  (%s)", tui.StyleMuted.Render(formatFileSize(vaultInfo.Size())))
	}

	printer.Successf("Pushed in %s%s", output.FormatDuration(duration), sizeStr)
	fmt.Fprintln(os.Stderr)

	return nil
}

func runSyncPull(cmd *cobra.Command, args []string) error {
	startTime := time.Now()

	backend, err := getSyncBackend()
	if err != nil {
		return err
	}

	vaultPath, err := getVaultPath()
	if err != nil {
		return err
	}

	printer.Printf("\n  %s Pulling vault from remote...\n\n",
		tui.StyleAccent.Render(tui.IconPull))

	// Verify passphrase will work with the pulled vault
	keychainMgr := crypto.NewKeychainManager(cfg.Auth.CachePassphrase, 0)
	_, err = crypto.GetIdentityFromConfig(cfg.Auth.Method, cfg.Auth.SSHKey, cfg.Auth.IdentityFile, keychainMgr)
	if err != nil {
		return err
	}

	if err := backend.Pull(vaultPath); err != nil {
		return fmt.Errorf("sync pull failed: %w", err)
	}

	duration := time.Since(startTime)
	printer.Successf("Pulled in %s", output.FormatDuration(duration))
	fmt.Fprintln(os.Stderr)

	return nil
}

func runSyncStatus(cmd *cobra.Command, args []string) error {
	backend, err := getSyncBackend()
	if err != nil {
		return err
	}

	status, err := backend.Status()
	if err != nil {
		return err
	}

	fmt.Fprintln(os.Stderr)
	printer.KeyValue("Backend", status.Backend)
	printer.KeyValue("Status", status.Message)
	if !status.LastSync.IsZero() {
		printer.KeyValue("Last sync", output.FormatRelativeTime(status.LastSync))
	}
	fmt.Fprintln(os.Stderr)

	return nil
}

func runSyncRemove(cmd *cobra.Command, args []string) error {
	cfg.Sync.Backend = ""
	cfg.Sync.Repo = ""
	cfg.Sync.LocalPath = ""

	configPath, _ := getConfigPath()
	if err := saveConfig(configPath); err != nil {
		return err
	}

	printer.Success("Sync configuration removed.")
	fmt.Fprintln(os.Stderr)
	return nil
}

func getSyncBackend() (intsync.SyncBackend, error) {
	if cfg.Sync.Backend == "" {
		return nil, fmt.Errorf("no sync backend configured. Run 'envault sync setup'")
	}

	configMap := map[string]string{
		"repo":           cfg.Sync.Repo,
		"branch":         cfg.Sync.Branch,
		"repo_path":      cfg.Sync.RepoPath,
		"commit_message": cfg.Sync.CommitMessage,
		"local_path":     cfg.Sync.LocalPath,
	}

	return intsync.NewBackend(cfg.Sync.Backend, configMap)
}

func getConfigPath() (string, error) {
	if flagConfigPath != "" {
		return flagConfigPath, nil
	}
	return defaultConfigPath()
}

func defaultConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return home + "/.envault/config.toml", nil
}

func saveConfig(path string) error {
	return saveConfigToPath(cfg, path)
}

func saveConfigToPath(c *cfgPkg.Config, path string) error {
	return cfgPkg.Save(c, path)
}

func formatFileSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	}
	return fmt.Sprintf("%.1f KB", float64(bytes)/1024)
}
