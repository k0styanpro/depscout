# Contributing

Thanks for taking the time to improve `depscout`.

## Development

Requirements:

- Go 1.26 or newer
- Git

Run the local checks before opening a pull request:

```bash
make fmt
make test
make build
```

## Pull Requests

Keep changes focused. A good pull request usually does one thing:

- adds one dependency health signal
- improves one report format
- fixes one bug
- improves documentation for one workflow

For behavior changes, include tests that fail without the change.

## Design Principles

- Explain every risk with evidence.
- Prefer deterministic local behavior.
- Keep default tests offline.
- Keep CI exit codes predictable.
- Avoid broad linting features that do not relate to dependency health.
