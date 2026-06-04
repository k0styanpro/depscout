package cli

import (
	"bytes"
	"strings"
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

	want := "depscout 1.2.3 (commit abc123, built 2026-06-04)"
	if got := strings.TrimSpace(out.String()); got != want {
		t.Fatalf("version output = %q, want %q", got, want)
	}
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

	want := "depscout 1.2.3 (commit abc123, built 2026-06-04)"
	if got := strings.TrimSpace(out.String()); got != want {
		t.Fatalf("version output = %q, want %q", got, want)
	}
}
