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
depscout scan --format sarif > depscout.sarif
depscout scan --fail-on high
depscout scan --dir ./services/api
depscout scan --config .depscout.json
depscout explain github.com/example/module
depscout version
```

Useful flags:

| Flag | Purpose |
| --- | --- |
| `--dir` | Scan a Go module outside the current directory. |
| `--json` | Write a stable JSON report for automation. |
| `--format` | Write `text`, `json`, or `sarif`. |
| `--config` | Read a config file. Defaults to `.depscout.json` in `--dir` when present. |
| `--fail-on` | Return exit code `1` when a risk level is at least `low`, `medium`, `high`, or `critical`. |
| `--timeout` | Bound external lookups. |
| `--github-token-env` | Read a GitHub token from an environment variable. Defaults to `GITHUB_TOKEN`. |
| `--gitlab-token-env` | Read a GitLab token from an environment variable. Defaults to `GITLAB_TOKEN`. |
| `--cache-dir` | Directory for OSV and forge lookup cache entries. |
| `--cache-ttl` | Cache TTL as a Go duration, for example `24h`. |
| `--no-cache` | Disable lookup caching. |

## Config File

`depscout` automatically reads `.depscout.json` from the scanned module directory when the file exists. Use `--config` to point at another file.

Example:

```json
{
  "ignore": [
    {
      "module": "github.com/acme/legacy",
      "version": "v1.2.3",
      "risk": "medium",
      "evidence": "forge.stale",
      "reason": "migration tracked in SECURITY-123",
      "expires": "2026-12-31"
    }
  ],
  "cache": {
    "enabled": true,
    "dir": ".depscout-cache",
    "ttl": "24h"
  }
}
```

Ignore rules suppress matching findings from normal output and `--fail-on` threshold checks. JSON output keeps suppressed findings under the `ignored` field with a `depscout.ignored` evidence item.

Ignore rule fields:

| Field | Purpose |
| --- | --- |
| `module` | Required module path. Supports `*`, `?`, and `[]` glob patterns. |
| `version` | Optional exact module version. |
| `risk` | Optional exact risk level: `ok`, `low`, `medium`, `high`, or `critical`. |
| `evidence` | Optional evidence code such as `osv.vulnerable` or `forge.stale`. |
| `reason` | Optional human-readable justification. |
| `expires` | Optional expiry date in `YYYY-MM-DD`; expired rules make the scan fail with exit code `2`. |

## What It Checks

| Signal | Source | Why it matters |
| --- | --- | --- |
| Direct vs transitive dependency | `go mod graph` | Direct dependencies usually need faster review. |
| Dependency paths | `go mod graph` | Shows why a transitive module is present. |
| Known vulnerabilities | OSV | Flags module-level vulnerability records. |
| Local license files | Go module cache | Highlights missing or unknown license data with SPDX-style classification for common licenses. |
| Archived repositories | GitHub or GitLab API | Archived dependencies are hard to maintain safely. |
| Stale repository activity | GitHub or GitLab API | Long inactivity can indicate maintenance risk. |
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
- ignored findings when config ignore rules match

## SARIF Output

```bash
depscout scan --format sarif > depscout.sarif
```

The SARIF output uses SARIF `2.1.0` and emits one result per non-ignored evidence item. Results point at `go.mod` because `depscout` reports module-level dependency health findings.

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

- GitHub annotations in addition to SARIF.
- SARIF upload workflow examples.
- GitLab self-host configuration.
- More ecosystems beyond Go modules.

## License

MIT
