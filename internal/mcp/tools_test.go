package mcp

import (
	"errors"
	"net/url"
	"testing"

	"github.com/rafaelescrich/asana-cli/internal/client"
)

// fakeGetter implements AsanaGetter by returning predefined data or an error.
type fakeGetter struct {
	user       *client.UserResponse
	workspaces *client.WorkspacesResponse
	tasks      *client.TasksResponse
	task       *client.TaskResponse
	getErr     error
}

func (f *fakeGetter) Get(path string, query url.Values, v any) error {
	if f.getErr != nil {
		return f.getErr
	}
	switch path {
	case "/users/me":
		if f.user != nil {
			*(v.(*client.UserResponse)) = *f.user
		}
	case "/workspaces":
		if f.workspaces != nil {
			*(v.(*client.WorkspacesResponse)) = *f.workspaces
		}
	case "/tasks":
		if f.tasks != nil {
			*(v.(*client.TasksResponse)) = *f.tasks
		}
	default:
		if len(path) > 7 && path[:7] == "/tasks/" && f.task != nil {
			*(v.(*client.TaskResponse)) = *f.task
		}
	}
	return nil
}

func TestRunWhoami(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		api := &fakeGetter{
			user: &client.UserResponse{
				Data: client.User{GID: "u1", Name: "Alice", Email: "alice@example.com"},
			},
		}
		out, err := RunWhoami(api)
		if err != nil {
			t.Fatalf("RunWhoami: %v", err)
		}
		if out.GID != "u1" || out.Name != "Alice" || out.Email != "alice@example.com" {
			t.Errorf("got %+v", out)
		}
	})

	t.Run("api error", func(t *testing.T) {
		api := &fakeGetter{getErr: errors.New("network error")}
		_, err := RunWhoami(api)
		if err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestRunWorkspaces(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		api := &fakeGetter{
			workspaces: &client.WorkspacesResponse{
				Data: []client.WorkspaceCompact{
					{GID: "w1", Name: "Workspace 1"},
					{GID: "w2", Name: "Workspace 2"},
				},
			},
		}
		out, err := RunWorkspaces(api)
		if err != nil {
			t.Fatalf("RunWorkspaces: %v", err)
		}
		if len(out.Workspaces) != 2 {
			t.Fatalf("len(Workspaces) = %d, want 2", len(out.Workspaces))
		}
		if out.Workspaces[0].GID != "w1" || out.Workspaces[1].Name != "Workspace 2" {
			t.Errorf("got %+v", out.Workspaces)
		}
	})
}

func TestRunTasksList(t *testing.T) {
	t.Run("missing filter", func(t *testing.T) {
		api := &fakeGetter{}
		_, err := RunTasksList(api, TasksListIn{})
		if err != errMissingFilter {
			t.Errorf("err = %v, want errMissingFilter", err)
		}
	})

	t.Run("by project", func(t *testing.T) {
		api := &fakeGetter{
			tasks: &client.TasksResponse{
				Data: []client.TaskCompact{
					{GID: "t1", Name: "Task 1", Completed: false},
				},
			},
		}
		out, err := RunTasksList(api, TasksListIn{ProjectGID: "p1"})
		if err != nil {
			t.Fatalf("RunTasksList: %v", err)
		}
		if len(out.Tasks) != 1 || out.Tasks[0].GID != "t1" || out.Tasks[0].Completed {
			t.Errorf("got %+v", out.Tasks)
		}
	})

	t.Run("by workspace", func(t *testing.T) {
		api := &fakeGetter{
			tasks: &client.TasksResponse{Data: []client.TaskCompact{}},
		}
		out, err := RunTasksList(api, TasksListIn{WorkspaceGID: "w1"})
		if err != nil {
			t.Fatalf("RunTasksList: %v", err)
		}
		if len(out.Tasks) != 0 {
			t.Errorf("got %d tasks", len(out.Tasks))
		}
	})
}

func TestRunTaskGet(t *testing.T) {
	t.Run("missing task_gid", func(t *testing.T) {
		api := &fakeGetter{}
		_, err := RunTaskGet(api, TaskGetIn{})
		if err != errMissingTaskGID {
			t.Errorf("err = %v, want errMissingTaskGID", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		api := &fakeGetter{
			task: &client.TaskResponse{
				Data: client.TaskCompact{GID: "t99", Name: "My Task", Completed: true, DueOn: "2025-01-15"},
			},
		}
		out, err := RunTaskGet(api, TaskGetIn{TaskGID: "t99"})
		if err != nil {
			t.Fatalf("RunTaskGet: %v", err)
		}
		if out.GID != "t99" || out.Name != "My Task" || !out.Completed || out.DueOn != "2025-01-15" {
			t.Errorf("got %+v", out)
		}
	})
}
