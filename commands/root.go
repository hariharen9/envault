// Package commands implements all envault CLI commands using cobra.
package commands

import (
	"fmt"
	"os"

	"github.com/hariharen9/envault/internal/config"
	"github.com/hariharen9/envault/internal/output"
	"github.com/spf13/cobra"
)

var (
	// Global flags
	flagVaultPath  string
	flagConfigPath string
	flagNoColor    bool
	flagJSON       bool
	flagQuiet      bool
	flagVerbose    bool

	// Build info (set by main.go)
	buildVersion = "dev"
	buildCommit  = "none"
	buildDate    = "unknown"

	// Shared printer
	printer *output.Printer

	// Shared config
	cfg *config.Config
)

// SetBuildInfo sets the build information from ldflags.
func SetBuildInfo(version, commit, date string) {
	buildVersion = version
	buildCommit = commit
	buildDate = date
}

var rootCmd = &cobra.Command{
	Use:   "envault",
	Short: "Your secrets. Every project. One command.",
	Long: `envault is an offline-first, encrypted vault for your .env files —
across every project, on every machine.

Push .env files to an encrypted vault, pull them back on any machine,
and never lose your secrets again.`,
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		// Setup output
		printer = output.NewPrinter(flagQuiet, flagVerbose, flagJSON, flagNoColor)

		// Setup colors
		if flagNoColor {
			output.SetupColors(false)
		} else {
			output.SetupColors(true)
		}

		// Load config (skip for init command)
		if cmd.Name() != "init" && cmd.Name() != "version" {
			var err error
			cfg, err = config.Load(flagConfigPath)
			if err != nil {
				printer.Warningf("Could not load config: %s", err)
				cfg = config.Default()
			}

			// Apply config overrides from flags
			if flagVaultPath != "" {
				cfg.Vault.Path = flagVaultPath
			}
			if flagNoColor {
				cfg.UI.Color = false
			}
		} else {
			cfg = config.Default()
		}
	},
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringVar(&flagVaultPath, "vault", "", "Override vault location")
	rootCmd.PersistentFlags().StringVar(&flagConfigPath, "config", "", "Override config location")
	rootCmd.PersistentFlags().BoolVar(&flagNoColor, "no-color", false, "Disable color output")
	rootCmd.PersistentFlags().BoolVar(&flagJSON, "json", false, "Output machine-readable JSON")
	rootCmd.PersistentFlags().BoolVar(&flagQuiet, "quiet", false, "Suppress all output except errors")
	rootCmd.PersistentFlags().BoolVar(&flagVerbose, "verbose", false, "Show debug information")

	// Register all commands
	rootCmd.AddCommand(
		initCmd,
		pushCmd,
		pullCmd,
		listCmd,
		statusCmd,
		diffCmd,
		historyCmd,
		rollbackCmd,
		restoreCmd,
		runCmd,
		syncCmd,
		importCmd,
		exportCmd,
		aliasCmd,
		addCmd,
		getCmd,
		editCmd,
		tagCmd,
		doctorCmd,
		gcCmd,
		hooksCmd,
		versionCmd,
	)
}

// getVaultPath resolves the vault path from flags, config, or default.
func getVaultPath() (string, error) {
	if flagVaultPath != "" {
		return flagVaultPath, nil
	}
	if cfg != nil && cfg.Vault.Path != "" {
		return cfg.Vault.Path, nil
	}
	return defaultVaultPath()
}

// defaultVaultPath returns ~/.envault/vault.age
func defaultVaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not determine home directory: %w", err)
	}
	return home + "/.envault/vault.age", nil
}

// exitWithError prints an error and returns the appropriate exit code.
func exitWithError(err error, code int) {
	printer.Error(err.Error())
	os.Exit(code)
}
