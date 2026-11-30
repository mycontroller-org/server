package regenerate

import (
	rootCmd "github.com/mycontroller-org/server/v2/cmd/client/command/root"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.Cmd.AddCommand(regenerateCmd)
	regenerateCmd.AddCommand(serviceAccountRegenerateCmd)
}

var regenerateCmd = &cobra.Command{
	Use:   "regenerate",
	Short: "Regenerates a secret, destroying the previous one",
	PreRun: func(cmd *cobra.Command, args []string) {
		rootCmd.UpdateStreams(cmd)
	},
}
