package cmd

import (
	"github.com/spf13/cobra"
)

// removeCmd represents the remove command
var removeCmd = &cobra.Command{
	Use:   "remove [short]",
	Short: "remove a url by the shortened name",
	Args:  cobra.ExactArgs(1),
	RunE:  removeURLShort,
}

func removeURLShort(cmd *cobra.Command, args []string) error {
	short := args[0]
	err := serviceURLShort.RemoveURL(short)
	if err != nil {
		return err
	}

	return nil
}

func init() {
	rootCmd.AddCommand(removeCmd)
}
