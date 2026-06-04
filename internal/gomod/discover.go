package gomod

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type Discovery struct {
	Root    ModuleInfo
	Modules []ModuleInfo
	Edges   []Edge
	Direct  map[string]bool
	Paths   map[string][]string
}

func Discover(ctx context.Context, dir string) (Discovery, error) {
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
		if os.IsNotExist(err) {
			return Discovery{}, fmt.Errorf("go.mod not found in %s", dir)
		}
		return Discovery{}, fmt.Errorf("stat go.mod: %w", err)
	}

	listOut, err := runGo(ctx, dir, "list", "-m", "-json", "all")
	if err != nil {
		return Discovery{}, err
	}
	modules, err := ParseModuleList(bytes.NewReader(listOut))
	if err != nil {
		return Discovery{}, err
	}
	root, ok := RootModule(modules)
	if !ok {
		return Discovery{}, fmt.Errorf("main module not found in go list output")
	}

	graphOut, err := runGo(ctx, dir, "mod", "graph")
	if err != nil {
		return Discovery{}, err
	}
	edges, err := ParseGraph(bytes.NewReader(graphOut))
	if err != nil {
		return Discovery{}, err
	}

	return Discovery{
		Root:    root,
		Modules: modules,
		Edges:   edges,
		Direct:  DirectDependencies(root.Path, edges),
		Paths:   DependencyPaths(root.Path, modules, edges),
	}, nil
}

func runGo(ctx context.Context, dir string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go %v failed: %s: %w", args, stderr.String(), err)
	}
	return out, nil
}
