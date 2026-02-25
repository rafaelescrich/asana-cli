package cmd

import (
	"fmt"
	"net/url"
	"os"

	"github.com/rafaelescrich/asana-cli/internal/client"
	"github.com/spf13/cobra"
)

var workspacesCmd = &cobra.Command{
	Use:   "workspaces",
	Short: "List workspaces visible to the current user",
	RunE:  runWorkspaces,
}

func init() {
	rootCmd.AddCommand(workspacesCmd)
}

func runWorkspaces(cmd *cobra.Command, args []string) error {
	c := Client()
	if c == nil {
		return fmt.Errorf("no token: set ASANA_ACCESS_TOKEN or use --token")
	}
	q := url.Values{}
	q.Set("opt_fields", "name,gid")
	var resp client.WorkspacesResponse
	if err := c.Get("/workspaces", q, &resp); err != nil {
		return err
	}
	for _, w := range resp.Data {
		fmt.Fprintf(os.Stdout, "%s  %s\n", w.GID, w.Name)
	}
	return nil
}
