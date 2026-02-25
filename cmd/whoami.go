package cmd

import (
	"fmt"
	"os"

	"github.com/rafaelescrich/asana-cli/internal/client"
	"github.com/spf13/cobra"
)

var whoamiCmd = &cobra.Command{
	Use:   "whoami",
	Short: "Show the current authenticated user",
	RunE:  runWhoami,
}

func init() {
	rootCmd.AddCommand(whoamiCmd)
}

func runWhoami(cmd *cobra.Command, args []string) error {
	c := Client()
	if c == nil {
		return fmt.Errorf("no token: set ASANA_ACCESS_TOKEN or use --token")
	}
	var resp client.UserResponse
	if err := c.Get("/users/me", nil, &resp); err != nil {
		return err
	}
	u := resp.Data
	fmt.Fprintf(os.Stdout, "GID:   %s\n", u.GID)
	fmt.Fprintf(os.Stdout, "Name:  %s\n", u.Name)
	if u.Email != "" {
		fmt.Fprintf(os.Stdout, "Email: %s\n", u.Email)
	}
	return nil
}
