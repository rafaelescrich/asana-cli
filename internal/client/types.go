package client

// Response types matching Asana API envelope and common resources.

// User is the current or requested user (e.g. from GET /users/me).
type User struct {
	GID          string `json:"gid"`
	Name         string `json:"name,omitempty"`
	Email        string `json:"email,omitempty"`
	ResourceType string `json:"resource_type,omitempty"`
	Workspaces   []Ref  `json:"workspaces,omitempty"`
}

// WorkspaceCompact is a workspace in list/get responses.
type WorkspaceCompact struct {
	GID          string `json:"gid"`
	Name         string `json:"name,omitempty"`
	ResourceType string `json:"resource_type,omitempty"`
}

// ProjectCompact is a project in list responses.
type ProjectCompact struct {
	GID          string `json:"gid"`
	Name         string `json:"name,omitempty"`
	ResourceType string `json:"resource_type,omitempty"`
}

// TaskCompact is a task in list/get responses.
type TaskCompact struct {
	GID          string `json:"gid"`
	Name         string `json:"name,omitempty"`
	ResourceType string `json:"resource_type,omitempty"`
	Completed    bool   `json:"completed,omitempty"`
	DueOn        string `json:"due_on,omitempty"`
}

// Ref is a generic reference (gid + optional name).
type Ref struct {
	GID  string `json:"gid"`
	Name string `json:"name,omitempty"`
}

// UserResponse wraps a single user (GET /users/me, GET /users/{gid}).
type UserResponse struct {
	Data User `json:"data"`
}

// WorkspacesResponse wraps a list of workspaces (GET /workspaces).
type WorkspacesResponse struct {
	Data []WorkspaceCompact `json:"data"`
	Next *NextPage          `json:"next_page,omitempty"`
}

// ProjectsResponse wraps a list of projects (GET /workspaces/{gid}/projects).
type ProjectsResponse struct {
	Data []ProjectCompact `json:"data"`
	Next *NextPage        `json:"next_page,omitempty"`
}

// TasksResponse wraps a list of tasks (GET /tasks, etc.).
type TasksResponse struct {
	Data []TaskCompact `json:"data"`
	Next *NextPage     `json:"next_page,omitempty"`
}

// TaskResponse wraps a single task (GET /tasks/{gid}).
type TaskResponse struct {
	Data TaskCompact `json:"data"`
}

// NextPage holds pagination cursor.
type NextPage struct {
	Offset string `json:"offset,omitempty"`
}
