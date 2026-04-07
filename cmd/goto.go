package cmd

import (
	"github.com/spf13/cobra"
)

// gotoCmd represents the goto command
var gotoCmd = &cobra.Command{
	Use:   "goto [shortened]",
	Short: "go to the url by passing the shortened",
	Args:  cobra.ExactArgs(1),
	RunE:  gotoURL,
}

func gotoURL(cmd *cobra.Command, args []string) error {
	short := args[0]
	err := serviceURLShort.GotoURL(short)
	if err != nil {
		return err
	}

	return nil
}

func init() {
	rootCmd.AddCommand(gotoCmd)
}
