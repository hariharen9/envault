package commands

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/hariharen9/envault/internal/config"
	"github.com/hariharen9/envault/internal/crypto"
	"github.com/hariharen9/envault/internal/identity"
	"github.com/hariharen9/envault/internal/tui"
	"github.com/spf13/cobra"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Check system dependencies and vault health",
	Long:  "Verifies that git is installed, the vault is accessible, and the configuration is valid.",
	RunE:  runDoctor,
}

func runDoctor(cmd *cobra.Command, args []string) error {
	fmt.Fprintln(os.Stderr)
	printer.Heading("envault doctor")

	issues := 0

	check := func(name string, success bool, err error, resolution string) {
		if success {
			printer.Printf("  %s %s\n", tui.StyleSuccess.Render(tui.IconSuccess), name)
		} else {
			issues++
			printer.Printf("  %s %s\n", tui.StyleError.Render(tui.IconError), tui.StyleError.Render(name))
			if err != nil {
				printer.Printf("    %s\n", tui.StyleMuted.Render(err.Error()))
			}
			if resolution != "" {
				printer.Printf("    %s %s\n", tui.StyleWarning.Render("Fix:"), resolution)
			}
		}
	}

	// 1. Dependencies
	printer.Subheading("\nDependencies")
	
	gitPath, err := exec.LookPath("git")
	check("Git installed", err == nil, err, "Install Git from https://git-scm.com")
	if err == nil {
		printer.Verbosef("Git path: %s", gitPath)
	}

	// 2. Configuration
	printer.Subheading("\nConfiguration")
	
	cfgPath, _ := config.DefaultConfigPath()
	_, err = os.Stat(cfgPath)
	check("Config file exists", err == nil, nil, "Run 'envault init' to create one")
	if err == nil {
		printer.Verbosef("Config path: %s", cfgPath)
	}

	// 3. Vault Status
	printer.Subheading("\nVault")
	
	vaultPath, _ := getVaultPath()
	info, err := os.Stat(vaultPath)
	check("Vault file exists", err == nil, nil, "Run 'envault init' to create one")
	if err == nil {
		printer.Verbosef("Vault path: %s", vaultPath)
		printer.Verbosef("Vault size: %d bytes", info.Size())
		printer.Verbosef("Last modified: %s", info.ModTime())

		// Try unlocking
		keychainMgr := crypto.NewKeychainManager(cfg.Auth.CachePassphrase, 0)
		_, err = crypto.GetIdentityFromConfig(cfg.Auth.Method, cfg.Auth.SSHKey, cfg.Auth.IdentityFile, keychainMgr)
		check("Vault decryption", err == nil, err, "Check your passphrase or identity file")
	}

	// 4. Current Project
	printer.Subheading("\nCurrent Project")
	
	dir, err := identity.GetWorkingDir()
	if err == nil {
		resolver := identity.NewResolver(dir)
		res, err := resolver.Resolve()
		check("Identity resolution", err == nil, err, "Ensure you are in a valid project directory")
		
		if err == nil {
			printer.Verbosef("Resolved ID: %s", res.ID)
			printer.Verbosef("Method: %s", res.Method)
			check("Identity stability", res.Stable, nil, "Run 'envault alias <name>' to set a stable identity")
			
			manifestPath := filepath.Join(dir, ".envault")
			_, err := os.Stat(manifestPath)
			if err == nil {
				printer.Verbosef("Manifest: .envault found")
				
				// Check git status of manifest
				if identity.IsGitInstalled() && identity.IsGitRepo(dir) {
					tracked := identity.IsFileTracked(dir, ".envault")
					check(".envault is tracked in Git", tracked, nil, "Run 'git add .envault'")
				}
			}
		}
	} else {
		check("Working directory", false, err, "Ensure the current directory exists and has permissions")
	}

	fmt.Fprintln(os.Stderr)
	
	if issues == 0 {
		printer.Success("Your system is ready. No issues found.")
	} else {
		printer.Warningf("Found %d issue%s that may need attention.", issues, pluralize(issues))
		// Don't exit with error to allow doctor to complete
	}

	return nil
}
