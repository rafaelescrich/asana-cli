package mcp

import (
	"testing"

	"github.com/rafaelescrich/asana-cli/internal/client"
)

func TestServer_BuildsWithClient(t *testing.T) {
	c := client.New("test-token")
	s, err := Server(c)
	if err != nil {
		t.Fatalf("Server: %v", err)
	}
	if s == nil {
		t.Fatal("server is nil")
	}
}
