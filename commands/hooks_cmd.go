package commands

import (
	"fmt"

	"github.com/hariharen9/envault/internal/hooks"
	"github.com/hariharen9/envault/internal/identity"
	"github.com/hariharen9/envault/internal/tui"
	"github.com/spf13/cobra"
)

var hooksCmd = &cobra.Command{
	Use:   "hooks",
	Short: "Manage git hooks and shell integration",
}

var hooksInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Install git hooks in the current repository",
	RunE:  runHooksInstall,
}

var hooksRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove git hooks from the current repository",
	RunE:  runHooksRemove,
}

var shellInitCmd = &cobra.Command{
	Use:    "shell-init <shell>",
	Short:  "Generate shell integration script",
	Hidden: true, // Typically called by shell profiles, not manually
	Args:   cobra.ExactArgs(1),
	RunE:   runShellInit,
}

func init() {
	hooksCmd.AddCommand(hooksInstallCmd, hooksRemoveCmd)
	rootCmd.AddCommand(shellInitCmd)
}

func runHooksInstall(cmd *cobra.Command, args []string) error {
	dir, err := identity.GetWorkingDir()
	if err != nil {
		return err
	}

	if err := hooks.InstallHooks(dir); err != nil {
		return fmt.Errorf("could not install hooks: %w", err)
	}

	printer.Successf("Git hooks installed in %s", tui.StyleFileName.Render(".git/hooks"))
	printer.Printf("  %s Auto-pull on checkout\n", tui.StyleSuccess.Render(tui.IconSuccess))
	printer.Printf("  %s Warn before committing .env files\n\n", tui.StyleSuccess.Render(tui.IconSuccess))

	return nil
}

func runHooksRemove(cmd *cobra.Command, args []string) error {
	dir, err := identity.GetWorkingDir()
	if err != nil {
		return err
	}

	if err := hooks.RemoveHooks(dir); err != nil {
		return fmt.Errorf("could not remove hooks: %w", err)
	}

	printer.Success("Git hooks removed.")
	return nil
}

func runShellInit(cmd *cobra.Command, args []string) error {
	shell := args[0]
	script, err := hooks.ShellInit(shell)
	if err != nil {
		return err
	}
	
	fmt.Print(script)
	return nil
}
