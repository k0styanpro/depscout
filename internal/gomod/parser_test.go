package gomod

import (
	"strings"
	"testing"
)

func TestParseModuleList(t *testing.T) {
	input := `{"Path":"example.com/app","Main":true,"Dir":"/tmp/app"}
{"Path":"github.com/acme/direct","Version":"v1.0.0","Dir":"/mod/direct"}
{"Path":"github.com/acme/transitive","Version":"v0.5.0","Indirect":true,"Replace":{"Path":"../transitive"}}`

	got, err := ParseModuleList(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseModuleList() error = %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	if !got[0].Main {
		t.Fatalf("root module Main = false, want true")
	}
	if got[2].Replace == nil || got[2].Replace.Path != "../transitive" {
		t.Fatalf("replace = %#v, want ../transitive", got[2].Replace)
	}
}

func TestParseGraph(t *testing.T) {
	input := `example.com/app github.com/acme/direct@v1.0.0
github.com/acme/direct@v1.0.0 github.com/acme/transitive@v0.5.0
`
	got, err := ParseGraph(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseGraph() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[1].Parent.Path != "github.com/acme/direct" || got[1].Child.Path != "github.com/acme/transitive" {
		t.Fatalf("unexpected edge: %#v", got[1])
	}
}

func TestDependencyPaths(t *testing.T) {
	modules := []ModuleInfo{
		{Path: "example.com/app", Main: true},
		{Path: "github.com/acme/direct", Version: "v1.0.0"},
		{Path: "github.com/acme/transitive", Version: "v0.5.0", Indirect: true},
	}
	edges := []Edge{
		{Parent: ModuleRef{Path: "example.com/app"}, Child: ModuleRef{Path: "github.com/acme/direct", Version: "v1.0.0"}},
		{Parent: ModuleRef{Path: "github.com/acme/direct", Version: "v1.0.0"}, Child: ModuleRef{Path: "github.com/acme/transitive", Version: "v0.5.0"}},
	}

	got := DependencyPaths("example.com/app", modules, edges)
	path := got["github.com/acme/transitive"]
	if len(path) != 1 || path[0] != "example.com/app -> github.com/acme/direct -> github.com/acme/transitive" {
		t.Fatalf("path = %#v", path)
	}
}
