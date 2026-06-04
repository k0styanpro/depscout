package cli

import (
	"bytes"
	"testing"
)

func TestRootVersionFlag(t *testing.T) {
	var out bytes.Buffer
	cmd := NewRootCommand(WithVersion("1.2.3", "abc123", "2026-06-04"))
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"--version"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	assertContains(t, out.String(), "depscout 1.2.3")
	assertContains(t, out.String(), "commit abc123")
	assertContains(t, out.String(), "built 2026-06-04")
}

func TestVersionCommand(t *testing.T) {
	var out bytes.Buffer
	cmd := NewRootCommand(WithVersion("1.2.3", "abc123", "2026-06-04"))
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"version"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	assertContains(t, out.String(), "depscout 1.2.3")
}
