package cmd

import (
	"bytes"
	"testing"
)

func TestRootCommand_HasSubcommands(t *testing.T) {
	want := map[string]bool{
		"whoami": false, "workspaces": false, "tasks": false, "projects": false, "mcp": false,
	}
	for _, c := range rootCmd.Commands() {
		if _, ok := want[c.Name()]; ok {
			want[c.Name()] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Errorf("subcommand %q not registered", name)
		}
	}
}

func TestExecute_HelpSucceeds(t *testing.T) {
	out := bytes.NewBuffer(nil)
	rootCmd.SetOut(out)
	rootCmd.SetErr(out)
	rootCmd.SetArgs([]string{"--help"})
	defer rootCmd.SetArgs(nil)

	err := Execute()
	if err != nil {
		t.Fatalf("Execute with --help: %v", err)
	}
	b := out.Bytes()
	if len(b) == 0 {
		t.Error("expected help output")
	}
	if !bytes.Contains(b, []byte("whoami")) || !bytes.Contains(b, []byte("workspaces")) {
		t.Errorf("help should mention whoami and workspaces, got: %s", b)
	}
}
