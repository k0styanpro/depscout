package gomod

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/k0styanpro/depscout/internal/model"
)

type ModuleInfo struct {
	Path     string       `json:"Path"`
	Version  string       `json:"Version"`
	Main     bool         `json:"Main"`
	Indirect bool         `json:"Indirect"`
	Dir      string       `json:"Dir"`
	Replace  *ReplaceInfo `json:"Replace"`
}

type ReplaceInfo struct {
	Path    string `json:"Path"`
	Version string `json:"Version"`
}

type ModuleRef struct {
	Path    string
	Version string
}

type Edge struct {
	Parent ModuleRef
	Child  ModuleRef
}

func ParseModuleList(r io.Reader) ([]ModuleInfo, error) {
	decoder := json.NewDecoder(r)
	var modules []ModuleInfo
	for {
		var module ModuleInfo
		if err := decoder.Decode(&module); err != nil {
			if err == io.EOF {
				return modules, nil
			}
			return nil, fmt.Errorf("parse go list module json: %w", err)
		}
		modules = append(modules, module)
	}
}

func ParseGraph(r io.Reader) ([]Edge, error) {
	scanner := bufio.NewScanner(r)
	var edges []Edge
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) != 2 {
			return nil, fmt.Errorf("parse go mod graph line %q: expected parent and child", line)
		}
		edges = append(edges, Edge{Parent: parseModuleRef(parts[0]), Child: parseModuleRef(parts[1])})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read go mod graph: %w", err)
	}
	return edges, nil
}

func ToModel(module ModuleInfo, direct bool) model.Module {
	replace := ""
	if module.Replace != nil {
		replace = module.Replace.Path
		if module.Replace.Version != "" {
			replace += "@" + module.Replace.Version
		}
	}
	return model.Module{
		Path:     module.Path,
		Version:  module.Version,
		Main:     module.Main,
		Direct:   direct,
		Indirect: module.Indirect,
		Replace:  replace,
		Dir:      module.Dir,
	}
}

func DirectDependencies(rootPath string, edges []Edge) map[string]bool {
	direct := map[string]bool{}
	for _, edge := range edges {
		if edge.Parent.Path == rootPath {
			direct[edge.Child.Path] = true
		}
	}
	return direct
}

func DependencyPaths(rootPath string, modules []ModuleInfo, edges []Edge) map[string][]string {
	children := map[string][]string{}
	for _, edge := range edges {
		children[edge.Parent.Path] = append(children[edge.Parent.Path], edge.Child.Path)
	}

	known := map[string]bool{}
	for _, module := range modules {
		known[module.Path] = true
	}

	result := map[string][]string{}
	var walk func(path []string, current string)
	walk = func(path []string, current string) {
		for _, child := range children[current] {
			if !known[child] {
				continue
			}
			next := append(append([]string{}, path...), child)
			result[child] = append(result[child], strings.Join(next, " -> "))
			if len(next) < 8 {
				walk(next, child)
			}
		}
	}
	walk([]string{rootPath}, rootPath)
	return result
}

func RootModule(modules []ModuleInfo) (ModuleInfo, bool) {
	for _, module := range modules {
		if module.Main {
			return module, true
		}
	}
	return ModuleInfo{}, false
}

func parseModuleRef(value string) ModuleRef {
	at := strings.LastIndex(value, "@")
	if at <= 0 {
		return ModuleRef{Path: value}
	}
	return ModuleRef{Path: value[:at], Version: value[at+1:]}
}
