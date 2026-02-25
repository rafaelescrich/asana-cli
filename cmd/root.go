package cmd

import (
	"os"

	"github.com/rafaelescrich/asana-cli/internal/client"
	"github.com/spf13/cobra"
)

var (
	token    string
	asanaCli *client.Client
)

// rootCmd represents the base command.
var rootCmd = &cobra.Command{
	Use:   "asana",
	Short: "CLI for the Asana API",
	Long:  "asana is a command-line client for the Asana API (https://developers.asana.com).",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		t := token
		if t == "" {
			t = os.Getenv("ASANA_ACCESS_TOKEN")
		}
		if t == "" {
			t = os.Getenv("ASANA_TOKEN")
		}
		if t == "" {
			return nil // allow help/version without token
		}
		asanaCli = client.New(t)
		return nil
	},
}

// Execute runs the root command (entrypoint from main).
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&token, "token", "t", "", "Personal access token (default: ASANA_ACCESS_TOKEN)")
}

// Client returns the configured Asana client, or nil if no token was set.
func Client() *client.Client {
	return asanaCli
}
