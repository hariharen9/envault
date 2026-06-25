package commands

import (
	"fmt"
	"os"

	"github.com/hariharen9/envault/internal/tui"
	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Fprintln(os.Stderr, tui.Banner())
		fmt.Fprintln(os.Stderr)
		
		fmt.Printf("  %s %s\n", tui.StyleMuted.Render("envault version"), tui.StyleAccent.Render(buildVersion))
		fmt.Printf("  %s %s\n", tui.StyleMuted.Render("commit"), buildCommit)
		fmt.Printf("  %s %s\n", tui.StyleMuted.Render("built"), buildDate)
		fmt.Println()
	},
}
