# AGENTS.md

## Project Overview

go-exp is a small, experimental collection of generic helpers for Go.

- Root package: `goexp` (documentation-only package declaration in `doc.go`)
- Subpackages:
  - `errorx`: error helpers
  - `iterx`: iterator helpers (`iter.Seq`)
  - `ptr`: pointer helpers
  - `slicex`: slice helpers, composes `iterx`
  - `slogx`: `log/slog` helpers
  - `util`: miscellaneous utilities

Design principles from the repository:

- Keep helpers small and composable
- Prefer standard library and zero external runtime dependencies
- Use generics where they improve clarity and safety

## Environment and Setup

- Minimum Go version: see the `go` directive in `go.mod`
- Tool versions (Go toolchain, golangci-lint, prek) are pinned in `mise.toml`; run `mise install`
- Module path: `github.com/min0625/go-exp`

Initial setup:

```bash
go version
go test ./...
```

## Development Workflow

Use Makefile targets as the canonical workflow:

```bash
make lint  # run golangci-lint checks
make test  # go test -race -failfast ./...
make cover # tests with coverage (coverage.out)
make check # every prek hook (check-tidy + lint + test included)
```

Notes:

- `make lint` and `make test` are validated and runnable in this repository.
- `make fix` applies auto-fixes from golangci-lint where available.
- `lint`/`fix` only report files changed since `NEW_FROM_REV` (default `HEAD`, so uncommitted changes only). This is deliberate: a stricter lint config must not force fixing old code at once. To lint every file, run `make lint NEW_FROM_REV=`.

### Git Hooks

[prek](https://prek.j178.dev/) runs the hooks in `.pre-commit-config.yaml`, including `lint` and `test`, on every commit.

- Install them with `prek install --allow-missing-config` (the devcontainer does this).
- A hook must never call `make check`, because that runs prek again.
- Do not edit files until a commit finishes: prek takes unstaged edits out of the working tree while hooks run.

## Testing Instructions

Run the full suite:

```bash
make test
```

Direct equivalent:

```bash
go test -race -failfast ./...
```

Current test layout:

- Example tests exist in `slicex/example_iter_test.go`.
- Many packages currently have no test files; keep this expected state in mind.

When changing behavior, add or update tests in the affected package.

## Code Style and Linting

Lint/format configuration is in `.golangci.yaml`.

- The repo uses golangci-lint v2-style config (`version: "2"`).
- Formatters include: `gofumpt`, `goimports`, `gci`, `golines`.
- Enabled linters include `govet`, `staticcheck`, `gosec`, `errcheck`, and others.

Important guardrails:

- Avoid modules blocked by `gomodguard_v2` (for example `github.com/pkg/errors`).
- `//nolint` directives must name the linter and explain why.
- Follow stdlib-first approach documented in README and lint policy.
- Use `any` instead of `interface{}` (enforced by `modernize`).

## CI and Pull Requests

GitHub Actions workflows:

- `.github/workflows/pr-check.yml`: `make check` on pull requests
- `.github/workflows/coverage.yml`: `make cover` and Codecov upload on pull requests, `main` and `v*` tags (needs the `CODECOV_TOKEN` secret)
- `.github/workflows/codeql.yml`: CodeQL analysis for Go
- `.github/workflows/verify-lockfile.yml`: `actions.lock` verification on pull requests and `main`

After changing any `uses:`, run `gh actions-lock` and commit `.github/workflows/actions.lock`; never edit that file by hand.

If the git hooks ran on every commit, nothing more is needed before a PR. Otherwise (hooks not installed, `--no-verify`, or a rebase, which skips them), run the same check as CI:

```bash
make check NEW_FROM_REV=origin/main
```

Minimum expectation for agent-generated changes:

1. Keep changes scoped to the target package(s).
2. Run lint and tests locally.
3. Update/add tests when behavior changes.

## Security Notes

- This project runs `gosec` via golangci-lint and CodeQL in CI.
- Do not introduce secrets, tokens, or credentials in source/tests.
- For randomness, use `math/rand/v2` only for non-cryptographic contexts unless requirements explicitly call for cryptographic randomness.

## Agent-Specific Guidance

When modifying this repository:

1. Prefer the smallest API-compatible change.
2. Preserve package boundaries and naming conventions (`*x` helper packages).
3. Keep helper functions generic and dependency-light.
4. If adding new helper families, place them in a focused subpackage rather than expanding unrelated files.
5. Update this file when commands, CI, or tooling expectations change.
