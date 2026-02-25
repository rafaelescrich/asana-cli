package mcp

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rafaelescrich/asana-cli/internal/client"
)

var (
	errMissingFilter  = errors.New("provide either project_gid or workspace_gid")
	errMissingTaskGID = errors.New("task_gid is required")
)

// Server runs an MCP server that exposes Asana API as tools over stdio.
func Server(c *client.Client) (*mcp.Server, error) {
	s := mcp.NewServer(&mcp.Implementation{Name: "asana", Version: "1.0.0"}, nil)
	api := AsanaGetter(c)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "asana_whoami",
		Description: "Get the currently authenticated Asana user (name, email, gid).",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct{}) (*mcp.CallToolResult, WhoamiOut, error) {
		out, err := RunWhoami(api)
		return nil, out, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "asana_workspaces",
		Description: "List all workspaces visible to the current user. Returns gid and name for each workspace.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct{}) (*mcp.CallToolResult, WorkspacesOut, error) {
		out, err := RunWorkspaces(api)
		return nil, out, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "asana_tasks_list",
		Description: "List tasks. Provide either project_gid (tasks in that project) or workspace_gid (current user's tasks in that workspace).",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in TasksListIn) (*mcp.CallToolResult, TasksListOut, error) {
		out, err := RunTasksList(api, in)
		return nil, out, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "asana_task_get",
		Description: "Get a single task by its GID. Returns name, completed, due_on, and gid.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in TaskGetIn) (*mcp.CallToolResult, TaskGetOut, error) {
		out, err := RunTaskGet(api, in)
		return nil, out, err
	})

	return s, nil
}

// RunStdio runs the Asana MCP server over stdin/stdout until the client disconnects.
func RunStdio(ctx context.Context, c *client.Client) error {
	srv, err := Server(c)
	if err != nil {
		return err
	}
	return srv.Run(ctx, &mcp.StdioTransport{})
}

// Output types for MCP tools (used as Out type param; must be JSON-serializable).

// WhoamiOut is the result of asana_whoami.
type WhoamiOut struct {
	GID   string `json:"gid"`
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
}

// WorkspaceItem is a workspace in list output.
type WorkspaceItem struct {
	GID  string `json:"gid"`
	Name string `json:"name"`
}

// WorkspacesOut is the result of asana_workspaces.
type WorkspacesOut struct {
	Workspaces []WorkspaceItem `json:"workspaces"`
}

// TasksListIn is the input for asana_tasks_list.
type TasksListIn struct {
	ProjectGID   string `json:"project_gid,omitempty"`
	WorkspaceGID string `json:"workspace_gid,omitempty"`
}

// TaskItem is a task in list output.
type TaskItem struct {
	GID       string `json:"gid"`
	Name      string `json:"name"`
	Completed bool   `json:"completed"`
	DueOn     string `json:"due_on,omitempty"`
}

// TasksListOut is the result of asana_tasks_list.
type TasksListOut struct {
	Tasks []TaskItem `json:"tasks"`
}

// TaskGetIn is the input for asana_task_get.
type TaskGetIn struct {
	TaskGID string `json:"task_gid"`
}

// TaskGetOut is the result of asana_task_get.
type TaskGetOut struct {
	GID       string `json:"gid"`
	Name      string `json:"name"`
	Completed bool   `json:"completed"`
	DueOn     string `json:"due_on,omitempty"`
}
