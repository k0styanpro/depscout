package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDepscoutHelpSmoke(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "depscout")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = "."
	build.Env = os.Environ()
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}

	run := exec.Command(bin, "--help")
	out, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("depscout --help failed: %v\n%s", err, out)
	}
	for _, want := range []string{"scan", "explain", "depscout"} {
		if !strings.Contains(string(out), want) {
			t.Fatalf("help output missing %q:\n%s", want, out)
		}
	}
}
