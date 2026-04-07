package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "lists all your shortened urls and urls",
	RunE:  listURLShort,
}

func listURLShort(cmd *cobra.Command, args []string) error {
	data, err := serviceURLShort.ListAll()
	if err != nil {
		return err
	}

	w := tabwriter.NewWriter(os.Stdout, 1, 1, 1, ' ', tabwriter.Debug)

	_, err = fmt.Fprintln(w, "shortened\t url")
	if err != nil {
		return err
	}

	for short, url := range data {
		_, err = fmt.Fprintf(w, "%s\t %s\n", short, url)
		if err != nil {
			return err
		}
	}

	err = w.Flush()
	if err != nil {
		return err
	}

	return nil
}

func init() {
	rootCmd.AddCommand(listCmd)
}
