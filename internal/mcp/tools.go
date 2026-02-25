package mcp

import (
	"net/url"

	"github.com/rafaelescrich/asana-cli/internal/client"
)

// AsanaGetter is the minimal API needed by MCP tools (for testing and production).
type AsanaGetter interface {
	Get(path string, query url.Values, v any) error
}

// RunWhoami returns the current authenticated user.
func RunWhoami(api AsanaGetter) (WhoamiOut, error) {
	var resp client.UserResponse
	if err := api.Get("/users/me", nil, &resp); err != nil {
		return WhoamiOut{}, err
	}
	return WhoamiOut{
		GID:   resp.Data.GID,
		Name:  resp.Data.Name,
		Email: resp.Data.Email,
	}, nil
}

// RunWorkspaces returns all workspaces visible to the current user.
func RunWorkspaces(api AsanaGetter) (WorkspacesOut, error) {
	q := url.Values{}
	q.Set("opt_fields", "gid,name")
	var resp client.WorkspacesResponse
	if err := api.Get("/workspaces", q, &resp); err != nil {
		return WorkspacesOut{}, err
	}
	list := make([]WorkspaceItem, len(resp.Data))
	for i, w := range resp.Data {
		list[i] = WorkspaceItem{GID: w.GID, Name: w.Name}
	}
	return WorkspacesOut{Workspaces: list}, nil
}

// RunTasksList returns tasks filtered by project_gid or workspace_gid.
func RunTasksList(api AsanaGetter, in TasksListIn) (TasksListOut, error) {
	q := url.Values{}
	q.Set("opt_fields", "gid,name,completed,due_on")
	if in.ProjectGID != "" {
		q.Set("project", in.ProjectGID)
	}
	if in.WorkspaceGID != "" {
		q.Set("workspace", in.WorkspaceGID)
		q.Set("assignee", "me")
	}
	if in.ProjectGID == "" && in.WorkspaceGID == "" {
		return TasksListOut{}, errMissingFilter
	}
	var resp client.TasksResponse
	if err := api.Get("/tasks", q, &resp); err != nil {
		return TasksListOut{}, err
	}
	list := make([]TaskItem, len(resp.Data))
	for i, t := range resp.Data {
		list[i] = TaskItem{GID: t.GID, Name: t.Name, Completed: t.Completed, DueOn: t.DueOn}
	}
	return TasksListOut{Tasks: list}, nil
}

// RunTaskGet returns a single task by GID.
func RunTaskGet(api AsanaGetter, in TaskGetIn) (TaskGetOut, error) {
	if in.TaskGID == "" {
		return TaskGetOut{}, errMissingTaskGID
	}
	q := url.Values{}
	q.Set("opt_fields", "gid,name,completed,due_on")
	var resp client.TaskResponse
	if err := api.Get("/tasks/"+url.PathEscape(in.TaskGID), q, &resp); err != nil {
		return TaskGetOut{}, err
	}
	t := resp.Data
	return TaskGetOut{
		GID:       t.GID,
		Name:      t.Name,
		Completed: t.Completed,
		DueOn:     t.DueOn,
	}, nil
}
