package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add [url] [shortened]",
	Short: "add the url and shortened version",
	Args:  cobra.ExactArgs(0),
	RunE:  addURLShort,
}

func addURLShort(cmd *cobra.Command, args []string) error {
	short, err := cmd.Flags().GetString("shortened")
	if err != nil {
		return err
	}
	url, err := cmd.Flags().GetString("url")
	if err != nil {
		return err
	}

	err = serviceURLShort.AddURLShort(short, url)
	if err != nil {
		return err
	}

	return nil
}

func init() {
	rootCmd.AddCommand(addCmd)

	addCmd.Flags().StringP("url", "u", "", "url")
	addCmd.Flags().StringP("shortened", "s", "", "shortened name for url")

	if err := addCmd.MarkFlagRequired("url"); err != nil {
		fmt.Println(err)
	}
	if err := addCmd.MarkFlagRequired("shortened"); err != nil {
		fmt.Println(err)
	}
}
