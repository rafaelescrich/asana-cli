package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/rafaelescrich/asana-cli/internal/client"
	"github.com/rafaelescrich/asana-cli/internal/mcp"
	"github.com/spf13/cobra"
)

var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "Run the Asana MCP server (for Cursor and other MCP clients)",
	Long: `Run the Model Context Protocol server over stdio. Cursor or another MCP client
can connect to this process and call Asana tools (whoami, workspaces, tasks).

Requires ASANA_ACCESS_TOKEN or ASANA_TOKEN in the environment or in .env.`,
	RunE: runMCP,
}

func init() {
	rootCmd.AddCommand(mcpCmd)
}

func runMCP(cmd *cobra.Command, args []string) error {
	t := token
	if t == "" {
		t = os.Getenv("ASANA_ACCESS_TOKEN")
	}
	if t == "" {
		t = os.Getenv("ASANA_TOKEN")
	}
	if t == "" {
		return fmt.Errorf("no token: set ASANA_ACCESS_TOKEN or ASANA_TOKEN (e.g. in .env) to run the MCP server")
	}
	c := client.New(t)
	ctx := context.Background()
	return mcp.RunStdio(ctx, c)
}
