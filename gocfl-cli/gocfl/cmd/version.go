package cmd

import (
	"fmt"

	gocflcli "github.com/ocfl-archive/gocfl/gocfl-cli"
	"github.com/ocfl-archive/gocfl/gocfl-cli/info"
	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "show version details and direct module dependencies",
	Long:  "Show version details of gocfl and the versions of directly used Go modules, similar to go.mod.",
	Args:  cobra.NoArgs,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return nil
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {},
	RunE: func(cmd *cobra.Command, args []string) error {
		_, err := fmt.Fprint(cmd.OutOrStdout(), info.FormatVersionInfo(gocflcli.GoMod))
		return err
	},
}

func initVersion() {
}
