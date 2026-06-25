package commands

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/hariharen9/envault/internal/crypto"
	"github.com/hariharen9/envault/internal/env"
	"github.com/hariharen9/envault/internal/identity"
	"github.com/hariharen9/envault/internal/tui"
	"github.com/hariharen9/envault/internal/vault"
	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run [flags] -- <command>",
	Short: "Inject secrets as environment variables at runtime",
	Long:  "Run a command with .env secrets injected as environment variables — no .env file written to disk.",
	RunE:  runRun,
	Args:  cobra.ArbitraryArgs,
}

var (
	runEnv       string
	runProject   string
	runOverlay   bool
	runNoOverlay bool
)

func init() {
	runCmd.Flags().StringVar(&runEnv, "env", "default", "Target environment")
	runCmd.Flags().StringVar(&runProject, "project", "", "Specify project")
	runCmd.Flags().BoolVar(&runOverlay, "overlay", true, "Layer on top of existing environment")
	runCmd.Flags().BoolVar(&runNoOverlay, "no-overlay", false, "Replace environment entirely")
}

func runRun(cmd *cobra.Command, args []string) error {
	// Find the command after --
	dashIdx := cmd.ArgsLenAtDash()
	if dashIdx < 0 || len(args) == 0 {
		return fmt.Errorf("usage: envault run -- <command>\n  Example: envault run -- npm run dev")
	}

	cmdArgs := args[dashIdx:]
	if len(cmdArgs) == 0 {
		return fmt.Errorf("no command specified after --")
	}

	vaultPath, err := getVaultPath()
	if err != nil {
		return err
	}

	// Resolve project
	dir, err := identity.GetWorkingDir()
	if err != nil {
		return err
	}

	projectID := runProject
	if projectID == "" {
		resolver := identity.NewResolver(dir)
		resolution, err := resolver.Resolve()
		if err != nil {
			return fmt.Errorf("could not determine project identity: %w", err)
		}
		projectID = resolution.ID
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

	project := v.GetProject(projectID)
	if project == nil {
		return fmt.Errorf("project %q not found in vault", projectID)
	}

	envData, ok := project.Environments[runEnv]
	if !ok {
		return fmt.Errorf("environment %q not found", runEnv)
	}

	// Collect all key-value pairs
	allVars := make(map[string]string)
	for _, envFile := range envData.Files {
		snap := envFile.LatestSnapshot()
		if snap == nil {
			continue
		}
		parsed := env.Parse(snap.Content)
		for _, entry := range parsed.Entries {
			allVars[entry.Key] = entry.Value
		}
	}

	// Build environment
	var cmdEnv []string
	if runOverlay && !runNoOverlay {
		cmdEnv = os.Environ()
	}

	for k, v := range allVars {
		cmdEnv = append(cmdEnv, k+"="+v)
	}

	printer.Successf("Injecting %d secrets (%s / %s) %s %s",
		len(allVars),
		project.Name,
		runEnv,
		tui.StyleAccent.Render("→"),
		strings.Join(cmdArgs, " "))
	fmt.Fprintln(os.Stderr)

	// Execute command
	child := exec.Command(cmdArgs[0], cmdArgs[1:]...)
	child.Dir = dir
	child.Env = cmdEnv
	child.Stdout = os.Stdout
	child.Stderr = os.Stderr
	child.Stdin = os.Stdin

	return child.Run()
}
