package cmd

import (
	"fmt"
	"net/url"
	"os"

	"github.com/rafaelescrich/asana-cli/internal/client"
	"github.com/spf13/cobra"
)

var (
	taskWorkspace string
	taskProject   string
	taskAssignee  string
)

var tasksCmd = &cobra.Command{
	Use:   "tasks",
	Short: "List or get tasks",
	Long:  "List tasks (optionally filtered by workspace/assignee or project) or get a single task by GID.",
	RunE:  runTasks,
}

func init() {
	rootCmd.AddCommand(tasksCmd)
	tasksCmd.Flags().StringVarP(&taskWorkspace, "workspace", "w", "", "Workspace GID (required with --assignee)")
	tasksCmd.Flags().StringVarP(&taskProject, "project", "p", "", "Project GID to list tasks from")
	tasksCmd.Flags().StringVarP(&taskAssignee, "assignee", "a", "", "Assignee GID (use 'me' for current user); requires --workspace")
}

func runTasks(cmd *cobra.Command, args []string) error {
	c := Client()
	if c == nil {
		return fmt.Errorf("no token: set ASANA_ACCESS_TOKEN or use --token")
	}

	// Single task: asana tasks <gid>
	if len(args) == 1 {
		return getTask(c, args[0])
	}
	// List: asana tasks [--project x] [--workspace x --assignee y]
	return listTasks(c)
}

func getTask(c *client.Client, gid string) error {
	q := url.Values{}
	q.Set("opt_fields", "name,completed,due_on,gid")
	var resp client.TaskResponse
	if err := c.Get("/tasks/"+url.PathEscape(gid), q, &resp); err != nil {
		return err
	}
	t := resp.Data
	done := " "
	if t.Completed {
		done = "x"
	}
	fmt.Fprintf(os.Stdout, "[%s] %s  (gid: %s)\n", done, t.Name, t.GID)
	if t.DueOn != "" {
		fmt.Fprintf(os.Stdout, "  due_on: %s\n", t.DueOn)
	}
	return nil
}

func listTasks(c *client.Client) error {
	q := url.Values{}
	q.Set("opt_fields", "name,completed,due_on,gid")
	if taskProject != "" {
		q.Set("project", taskProject)
	}
	if taskWorkspace != "" {
		q.Set("workspace", taskWorkspace)
	}
	if taskAssignee != "" {
		q.Set("assignee", taskAssignee)
	} else if taskWorkspace != "" {
		q.Set("assignee", "me")
	}
	if taskProject == "" && taskWorkspace == "" {
		return fmt.Errorf("list requires --project <gid> or --workspace <gid> (for your tasks in that workspace)")
	}

	var resp client.TasksResponse
	if err := c.Get("/tasks", q, &resp); err != nil {
		return err
	}
	for _, t := range resp.Data {
		done := " "
		if t.Completed {
			done = "x"
		}
		fmt.Fprintf(os.Stdout, "[%s] %s  %s\n", done, t.GID, t.Name)
	}
	return nil
}
