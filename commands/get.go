package commands

import (
	"fmt"
	"os"

	"github.com/hariharen9/envault/internal/crypto"
	"github.com/hariharen9/envault/internal/env"
	"github.com/hariharen9/envault/internal/identity"
	"github.com/hariharen9/envault/internal/vault"
	"github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
	Use:   "get <KEY>",
	Short: "Get a single secret from the vault",
	Long:  "Fetch and print a specific secret directly from the vault.",
	RunE:  runGet,
	Args:  cobra.ExactArgs(1),
}

var (
	getEnv  string
	getFile string
)

func init() {
	getCmd.Flags().StringVar(&getEnv, "env", "default", "Target environment")
	getCmd.Flags().StringVar(&getFile, "file", "", "Target file (searches all if not set)")
}

func runGet(cmd *cobra.Command, args []string) error {
	key := args[0]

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

	envData, ok := project.Environments[getEnv]
	if !ok {
		return fmt.Errorf("environment %q not found", getEnv)
	}

	for _, f := range envData.Files {
		if getFile != "" && f.Filename != getFile {
			continue
		}

		snap := f.LatestSnapshot()
		if snap == nil {
			continue
		}

		parsed := env.Parse(snap.Content)
		if val, exists := parsed.Get(key); exists {
			fmt.Println(val)
			return nil
		}
	}

	// Make output quiet for scripting
	if !flagQuiet {
		printer.Errorf("Key %q not found in environment %q", key, getEnv)
	}
	os.Exit(1)
	return nil
}
