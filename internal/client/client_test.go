package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestClient_Get_Success(t *testing.T) {
	want := UserResponse{Data: User{GID: "123", Name: "Test User", Email: "test@example.com"}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/users/me" {
			t.Errorf("path = %s, want /users/me", r.URL.Path)
		}
		if auth := r.Header.Get("Authorization"); auth != "Bearer secret" {
			t.Errorf("Authorization = %s, want Bearer secret", auth)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(want)
	}))
	defer server.Close()

	c := New("secret")
	c.BaseURL = server.URL
	c.HTTPClient = server.Client()

	var got UserResponse
	if err := c.Get("/users/me", nil, &got); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Data.GID != want.Data.GID || got.Data.Name != want.Data.Name {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestClient_Get_WithQuery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "opt_fields=name%2Cgid" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(WorkspacesResponse{Data: []WorkspaceCompact{{GID: "w1", Name: "Workspace 1"}}})
	}))
	defer server.Close()

	c := New("token")
	c.BaseURL = server.URL
	c.HTTPClient = server.Client()

	q := url.Values{}
	q.Set("opt_fields", "name,gid")
	var resp WorkspacesResponse
	if err := c.Get("/workspaces", q, &resp); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(resp.Data) != 1 || resp.Data[0].GID != "w1" {
		t.Errorf("got %+v", resp.Data)
	}
}

func TestClient_Get_ErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"errors":[{"message":"Forbidden"}]}`))
	}))
	defer server.Close()

	c := New("token")
	c.BaseURL = server.URL
	c.HTTPClient = server.Client()

	var v UserResponse
	err := c.Get("/users/me", nil, &v)
	if err == nil {
		t.Fatal("expected error")
	}
	if err.Error() == "" {
		t.Error("error message should not be empty")
	}
}

func TestClient_Post_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Content-Type = %s", r.Header.Get("Content-Type"))
		}
		w.WriteHeader(http.StatusCreated)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(TaskResponse{Data: TaskCompact{GID: "456", Name: "New Task"}})
	}))
	defer server.Close()

	c := New("token")
	c.BaseURL = server.URL
	c.HTTPClient = server.Client()

	var resp TaskResponse
	if err := c.Post("/tasks", map[string]string{"name": "New Task"}, &resp); err != nil {
		t.Fatalf("Post: %v", err)
	}
	if resp.Data.GID != "456" || resp.Data.Name != "New Task" {
		t.Errorf("got %+v", resp.Data)
	}
}

func TestClient_NoToken_NoAuthHeader(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth := r.Header.Get("Authorization"); auth != "" {
			t.Errorf("expected no Authorization header when token empty, got %s", auth)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(UserResponse{Data: User{}})
	}))
	defer server.Close()

	c := New("")
	c.BaseURL = server.URL
	c.HTTPClient = server.Client()

	var v UserResponse
	if err := c.Get("/users/me", nil, &v); err != nil {
		t.Fatalf("Get: %v", err)
	}
}
