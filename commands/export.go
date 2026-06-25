package commands

import (
	"fmt"

	"github.com/hariharen9/envault/internal/crypto"
	"github.com/hariharen9/envault/internal/identity"
	"github.com/hariharen9/envault/internal/vault"
	"github.com/spf13/cobra"
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Print decrypted .env contents to stdout",
	Long:  "Decrypts and prints the current environment variables to stdout for piping or redirection.",
	RunE:  runExport,
}

var exportEnv string

func init() {
	exportCmd.Flags().StringVar(&exportEnv, "env", "default", "Target environment")
}

func runExport(cmd *cobra.Command, args []string) error {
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
		return fmt.Errorf("project not found in vault")
	}

	envData, ok := project.Environments[exportEnv]
	if !ok {
		return fmt.Errorf("environment %q not found", exportEnv)
	}

	for _, f := range envData.Files {
		snap := f.LatestSnapshot()
		if snap != nil {
			fmt.Print(snap.Content)
		}
	}

	return nil
}
