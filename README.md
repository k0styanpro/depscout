# depscout

[![CI](https://github.com/k0styanpro/depscout/actions/workflows/ci.yml/badge.svg)](https://github.com/k0styanpro/depscout/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/k0styanpro/depscout.svg)](https://pkg.go.dev/github.com/k0styanpro/depscout)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

`depscout` tells Go developers whether their dependencies look healthy enough to trust, with explainable risk findings for local development and CI.

It complements `govulncheck`: vulnerability records are one input, but `depscout` also reports repository health, release hygiene, local license signals, direct/transitive status, and dependency paths.

## Quick Start

```bash
go install github.com/k0styanpro/depscout/cmd/depscout@latest
depscout scan
```

Example output:

```text
Dependency Health Report

HIGH  github.com/old/lib v1.2.3
      High dependency health risk
      osv.vulnerable: 1 known vulnerability record(s): GHSA-1111
      Used by: example.com/app -> github.com/old/lib

OK    github.com/go-chi/chi/v5 v5.2.3
      No concerning signals found
```

## Usage

```bash
depscout scan
depscout scan --json
depscout scan --fail-on high
depscout scan --dir ./services/api
depscout explain github.com/example/module
depscout version
```

Useful flags:

| Flag | Purpose |
| --- | --- |
| `--dir` | Scan a Go module outside the current directory. |
| `--json` | Write a stable JSON report for automation. |
| `--fail-on` | Return exit code `1` when a risk level is at least `low`, `medium`, `high`, or `critical`. |
| `--timeout` | Bound external lookups. |
| `--github-token-env` | Read a GitHub token from an environment variable. Defaults to `GITHUB_TOKEN`. |

## What It Checks

| Signal | Source | Why it matters |
| --- | --- | --- |
| Direct vs transitive dependency | `go mod graph` | Direct dependencies usually need faster review. |
| Dependency paths | `go mod graph` | Shows why a transitive module is present. |
| Known vulnerabilities | OSV | Flags module-level vulnerability records. |
| Local license files | Go module cache | Highlights missing or unknown license data. |
| Archived repositories | GitHub API | Archived dependencies are hard to maintain safely. |
| Stale repository activity | GitHub API | Long inactivity can indicate maintenance risk. |
| Local replacements | `go list -m -json all` | Local replaces can hide unreleased or non-reproducible code. |

## CI

```yaml
name: Dependency Health

on:
  pull_request:
  push:
    branches: [main]

jobs:
  depscout:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - uses: actions/setup-go@v6
        with:
          go-version: '1.26'
      - run: go install github.com/k0styanpro/depscout/cmd/depscout@latest
      - run: depscout scan --fail-on high
```

Exit codes:

- `0`: scan completed and no finding met the failure threshold.
- `1`: scan completed and at least one finding met the failure threshold.
- `2`: scan could not complete.

## JSON Output

```bash
depscout scan --json > depscout-report.json
```

The JSON report includes:

- root module
- generated timestamp
- module path and version
- risk level
- evidence items
- dependency paths

## Scope

`depscout` reports module-level dependency health signals. It does not claim call-path reachability or exploitability.

Use `govulncheck` when you need source-level vulnerability reachability analysis. Use `depscout` when you want a broader dependency health review that also considers repository and release hygiene.

## Development

```bash
make fmt
make test
make build
make scan
```

## Roadmap

- Config file with documented ignore rules.
- SARIF or GitHub annotations.
- Result caching for large repositories.
- GitLab repository metadata.
- More precise license classification.

## License

MIT
