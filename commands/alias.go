package commands

import (
	"fmt"

	"github.com/hariharen9/envault/internal/identity"
	"github.com/hariharen9/envault/internal/tui"
	"github.com/spf13/cobra"
)

var aliasCmd = &cobra.Command{
	Use:   "alias <name>",
	Short: "Set a stable identity for the current project",
	Long:  "Creates a .envault file with a stable project name to ensure it resolves the same on all machines.",
	RunE:  runAlias,
	Args:  cobra.ExactArgs(1),
}

func runAlias(cmd *cobra.Command, args []string) error {
	name := args[0]
	id := identity.Normalize(name)

	dir, err := identity.GetWorkingDir()
	if err != nil {
		return err
	}

	manifest := &identity.Manifest{
		ID:   id,
		Name: name,
	}

	if err := identity.WriteManifest(dir, manifest); err != nil {
		return fmt.Errorf("could not write .envault file: %w", err)
	}

	printer.Successf("Project identity set to %s (ID: %s)",
		tui.StyleAccent.Render(name),
		tui.StyleMuted.Render(id))
	printer.Printf("\n  %s Commit the %s file to your repository.\n\n",
		tui.StyleMuted.Render("Tip:"),
		tui.StyleFileName.Render(".envault"))

	return nil
}
