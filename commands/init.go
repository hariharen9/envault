package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/hariharen9/envault/internal/config"
	"github.com/hariharen9/envault/internal/crypto"
	"github.com/hariharen9/envault/internal/tui"
	"github.com/hariharen9/envault/internal/vault"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new vault",
	Long:  "Create a new encrypted vault to store your .env files.",
	RunE:  runInit,
}

var (
	initPassphrase  bool
	initSSHKey      string
	initIdentity    string
	initForce       bool
)

func init() {
	initCmd.Flags().BoolVar(&initPassphrase, "passphrase", false, "Use passphrase authentication (default)")
	initCmd.Flags().StringVar(&initSSHKey, "ssh-key", "", "Use SSH key for authentication")
	initCmd.Flags().StringVar(&initIdentity, "identity", "", "Use age identity file")
	initCmd.Flags().BoolVar(&initForce, "force", false, "Overwrite existing vault (DANGEROUS)")
}

func runInit(cmd *cobra.Command, args []string) error {
	// Print banner
	fmt.Fprintln(os.Stderr, tui.Banner())
	fmt.Fprintln(os.Stderr)
	fmt.Fprintln(os.Stderr, tui.Tagline())
	fmt.Fprintln(os.Stderr)

	// Determine vault path
	vaultPath, err := getVaultPath()
	if err != nil {
		return err
	}

	vm := vault.NewVaultManager(vaultPath)

	// Check if vault already exists
	if vm.Exists() && !initForce {
		printer.Error("Vault already exists at " + vaultPath)
		printer.Printf("\n  To overwrite (DANGEROUS): envault init --force\n")
		printer.Printf("  To use a different path:   envault init --vault <path>\n\n")
		return fmt.Errorf("vault already exists")
	}

	if vm.Exists() && initForce {
		confirmed, err := tui.RunConfirmDangerous(
			"This will DESTROY your existing vault and all stored secrets.",
			"destroy",
		)
		if err != nil || !confirmed {
			printer.Info("Aborted.")
			return nil
		}
		// Backup before destroying
		_ = vm.Backup()
	}

	// Choose authentication method
	var identity crypto.Identity
	authMethod := "passphrase"

	if initSSHKey != "" {
		// SSH key specified
		authMethod = "ssh"
		identity, err = crypto.NewSSHKeyIdentity(initSSHKey)
		if err != nil {
			return fmt.Errorf("could not use SSH key: %w", err)
		}
		printer.Successf("Using SSH key: %s", initSSHKey)
	} else if initIdentity != "" {
		// Age identity file specified
		authMethod = "identity"
		identity = crypto.NewAgeFileIdentity(initIdentity)
		printer.Successf("Using age identity: %s", initIdentity)
	} else if !initPassphrase && crypto.IsStdinTerminal() {
		// Interactive: let user choose
		selected, err := tui.RunSelect("Choose authentication method:", []tui.SelectItem{
			{Label: "Passphrase", Description: "memorable, portable", Value: "passphrase"},
			{Label: "SSH key", Description: "~/.ssh/id_ed25519", Value: "ssh"},
			{Label: "age identity", Description: "advanced", Value: "identity"},
		})
		if err != nil || selected == nil {
			return fmt.Errorf("cancelled")
		}

		switch selected.Value {
		case "ssh":
			authMethod = "ssh"
			// Find default SSH key
			home, _ := os.UserHomeDir()
			sshKey := filepath.Join(home, ".ssh", "id_ed25519")
			if _, err := os.Stat(sshKey); os.IsNotExist(err) {
				sshKey = filepath.Join(home, ".ssh", "id_rsa")
			}
			identity, err = crypto.NewSSHKeyIdentity(sshKey)
			if err != nil {
				return fmt.Errorf("could not use SSH key: %w", err)
			}
			printer.Successf("Using SSH key: %s", sshKey)

		case "identity":
			authMethod = "identity"
			path, err := tui.RunInput("Identity file path:", "~/.age/key.txt")
			if err != nil {
				return fmt.Errorf("cancelled")
			}
			identity = crypto.NewAgeFileIdentity(path)
			printer.Successf("Using age identity: %s", path)

		default:
			// Fall through to passphrase
		}
	}

	// Passphrase (default)
	if identity == nil {
		authMethod = "passphrase"
		pass, err := crypto.PromptNewPassphrase()
		if err != nil {
			return err
		}
		identity = crypto.NewPassphraseIdentity(pass)
	}

	// Create vault
	startTime := time.Now()
	if err := vm.Create(identity); err != nil {
		return fmt.Errorf("could not create vault: %w", err)
	}

	// Save config
	newCfg := config.Default()
	newCfg.Vault.Path = vaultPath
	newCfg.Auth.Method = authMethod
	if initSSHKey != "" {
		newCfg.Auth.SSHKey = initSSHKey
	}
	if initIdentity != "" {
		newCfg.Auth.IdentityFile = initIdentity
	}

	configPath, err := config.DefaultConfigPath()
	if err == nil {
		if err := config.Save(newCfg, configPath); err != nil {
			printer.Warningf("Could not save config: %s", err)
		}
	}

	duration := time.Since(startTime)

	fmt.Fprintln(os.Stderr)
	printer.Successf("Vault created at %s", vaultPath)
	if configPath != "" {
		printer.Successf("Config written to %s", configPath)
	}
	fmt.Fprintln(os.Stderr)
	printer.Printf("  %s\n\n", tui.StyleMuted.Render(fmt.Sprintf("Done in %s", duration.Round(time.Millisecond))))
	printer.Printf("  Next: cd into any project and run %s\n\n", tui.StyleAccent.Render("envault push"))

	return nil
}
