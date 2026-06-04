package cli

import (
	"bytes"
	"testing"
)

func TestRootCommandHelp(t *testing.T) {
	var out bytes.Buffer
	cmd := NewRootCommand()
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"--help"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	got := out.String()
	assertContains(t, got, "depscout")
	assertContains(t, got, "scan")
	assertContains(t, got, "explain")
}

func assertContains(t *testing.T, got string, want string) {
	t.Helper()
	if !bytes.Contains([]byte(got), []byte(want)) {
		t.Fatalf("output %q does not contain %q", got, want)
	}
}
