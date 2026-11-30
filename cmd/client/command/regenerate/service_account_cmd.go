package regenerate

import (
	"fmt"
	"strings"

	rootCmd "github.com/mycontroller-org/server/v2/cmd/client/command/root"
	svcAccountTY "github.com/mycontroller-org/server/v2/pkg/types/service_account"

	"github.com/spf13/cobra"
)

var saUser string

var serviceAccountRegenerateCmd = &cobra.Command{
	Use:     "service-account <alias> <name-or-id>",
	Aliases: []string{"service-accounts", "sa"},
	Short:   "Destroys the service account token and prints a new one",
	Example: `  myc regenerate service-account <alias> ci-bot
  myc regenerate sa <alias> ci-bot --user alice`,
	Args:          cobra.ExactArgs(2),
	SilenceUsage:  true,
	SilenceErrors: true,
	PreRun: func(cmd *cobra.Command, args []string) {
		rootCmd.UpdateStreams(cmd)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := regenerateServiceAccount(args[0], args[1]); err != nil {
			return fmt.Errorf("error:%s", err)
		}
		return nil
	},
}

func init() {
	serviceAccountRegenerateCmd.Flags().StringVarP(&saUser, "user", "u", "", "username or user id when the account name is not unique")
}

func regenerateServiceAccount(alias, selector string) error {
	selector = strings.TrimSpace(selector)
	if selector == "" {
		return fmt.Errorf("name or id is required")
	}
	client := rootCmd.MustClient(alias)
	account, err := client.FindServiceAccount(selector, selector, saUser)
	if err != nil {
		return err
	}
	if account == nil {
		return fmt.Errorf("service-account %s is not present", selector)
	}
	created, err := client.RegenerateServiceAccount(account.ID)
	if err != nil {
		return err
	}
	if created == nil || created.Token == "" {
		return fmt.Errorf("token was not returned")
	}

	out := rootCmd.IOStreams.Out
	_, _ = fmt.Fprintf(out, "service-account: %s\n", tableName(account))
	_, _ = fmt.Fprintln(out, "The previous token no longer works.")
	_, _ = fmt.Fprintln(out, "Save this token now. It will not be shown again.")
	_, _ = fmt.Fprintln(out, created.Token)
	return nil
}

func tableName(account *svcAccountTY.ServiceAccount) string {
	if account.Username != "" {
		return account.Username + "." + account.Name
	}
	return account.Name
}
