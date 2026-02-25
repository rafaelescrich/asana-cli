package cmd

import (
	"fmt"
	"net/url"
	"os"

	"github.com/rafaelescrich/asana-cli/internal/client"
	"github.com/spf13/cobra"
)

var projectWorkspace string

var projectsCmd = &cobra.Command{
	Use:   "projects",
	Short: "List projects in a workspace",
	Long:  "List projects in the given workspace. Use --workspace with a workspace GID (from 'asana workspaces').",
	RunE:  runProjects,
}

func init() {
	rootCmd.AddCommand(projectsCmd)
	projectsCmd.Flags().StringVarP(&projectWorkspace, "workspace", "w", "", "Workspace GID (required)")
}

func runProjects(cmd *cobra.Command, args []string) error {
	c := Client()
	if c == nil {
		return fmt.Errorf("no token: set ASANA_ACCESS_TOKEN or use --token")
	}
	if projectWorkspace == "" {
		return fmt.Errorf("--workspace is required (e.g. asana projects -w <workspace_gid>)")
	}
	q := url.Values{}
	q.Set("opt_fields", "name,gid")
	var resp client.ProjectsResponse
	if err := c.Get("/workspaces/"+url.PathEscape(projectWorkspace)+"/projects", q, &resp); err != nil {
		return err
	}
	for _, p := range resp.Data {
		fmt.Fprintf(os.Stdout, "%s  %s\n", p.GID, p.Name)
	}
	return nil
}
