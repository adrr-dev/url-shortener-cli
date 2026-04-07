// Package cmd contains the commands
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "url-shortener-cli",
	Short: "add urls and shortened names to open",
	Long:  `add urls and shortened names to then be able to open by running command and the shortened name`,
}

type ServiceURLShort interface {
	FetchURL(short string) (string, error)
	ListAll() (map[string]string, error)
	AddURLShort(short, url string) error
	RemoveURL(short string) error
	GotoURL(short string) error
}

var serviceURLShort ServiceURLShort

func SetService(s ServiceURLShort) {
	serviceURLShort = s
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
}
