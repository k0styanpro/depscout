# depscout

`depscout` tells Go developers whether their dependencies look healthy enough to trust, with explainable risk findings for local development and CI.

It complements `govulncheck`: vulnerability records are one input, but `depscout` also reports repository health, release hygiene, local license signals, direct/transitive status, and dependency paths.

## Install

```bash
go install github.com/k0styan/depscout/cmd/depscout@latest
```

## Usage

```bash
depscout scan
depscout scan --json
depscout scan --fail-on high
depscout explain github.com/example/module
```

Example:

```text
Dependency Health Report

HIGH  github.com/old/lib v1.2.3
      High dependency health risk
      osv.vulnerable: 1 known vulnerability record(s): GHSA-1111
      Used by: example.com/app -> github.com/old/lib
```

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
      - run: go install github.com/k0styan/depscout/cmd/depscout@latest
      - run: depscout scan --fail-on high
```

## Exit Codes

- `0`: scan completed and no finding met the failure threshold.
- `1`: scan completed and at least one finding met the failure threshold.
- `2`: scan could not complete.

## Data Sources

- Go module metadata from `go list -m -json all`
- Module graph edges from `go mod graph`
- Known vulnerability records from OSV
- GitHub repository metadata for `github.com/owner/repo` modules
- Local license files in the Go module cache

## Scope

`depscout` reports module-level dependency health signals. It does not claim call-path reachability or exploitability.
