# Agent Guidelines

## Project Overview

go-exp is a small, experimental collection of generic helpers for Go.

- Root package: `goexp` (documentation-only package declaration in `doc.go`)
- Subpackages:
  - `errorx`: error helpers
  - `iterx`: iterator helpers (`iter.Seq`, `iter.Seq2`)
  - `ptr`: pointer helpers
  - `slicex`: slice helpers, composes `iterx`
  - `slogx`: `log/slog` helpers
  - `util`: miscellaneous utilities

Design principles from the repository:

- Keep helpers small and composable
- Prefer standard library and zero external runtime dependencies
- Use generics where they improve clarity and safety

## Environment and Setup

- Minimum Go version: see the `go` directive in `go.mod`. Raise it only when the code needs a newer Go, because users must follow; it does not track the toolchain. It is older than the toolchain in `mise.toml`, so code that uses a newer standard library API passes `make test` but fails `make test-min-go`.
- Tool versions (Go toolchain, golangci-lint, gitleaks, prek) are pinned in `mise.toml`; run `mise install`
- `mise.lock` holds the checksums. To upgrade a tool, change its version in `mise.toml`, run `mise lock`, and commit both files; CI installs with `--locked` and fails if they disagree. Dependabot does not cover mise, so these upgrades are manual.
- `min_version` in `mise.toml` is the oldest mise release that reads the format of `mise.lock`; older releases install tools without checking the checksums. Raise it when `mise lock --upgrade` moves the file to a newer format.
- Module path: `github.com/min0625/go-exp`

## Development Workflow

Use Makefile targets as the canonical workflow:

```bash
make lint  # run golangci-lint checks
make test  # go test -race -failfast ./...
make test-min-go # make test with the minimum Go version, read from go.mod
make cover # tests with coverage (coverage.out)
make check # every prek hook (check-tidy + lint + test + test-min-go included)
```

Notes:

- `make fix` runs `go mod tidy`, then applies golangci-lint auto-fixes where available.
- `lint`/`fix` only report files changed since `NEW_FROM_REV` (default `HEAD`, so uncommitted changes only). This is deliberate: a stricter lint config must not force fixing old code at once. To lint every file, run `make lint NEW_FROM_REV=`.

### Git Hooks

[prek](https://prek.j178.dev/) runs the hooks in `.pre-commit-config.yaml`, including `lint`, `test` and `test-min-go`, on every commit.

- Install them with `prek install --allow-missing-config` (the devcontainer does this); prefix it with `mise exec --` if mise is not activated in your shell.
- Commits also need `go`, `golangci-lint` and `gitleaks` on `PATH`, from mise or your own install.
- A hook must never call `make check`, because that runs prek again.
- Do not edit files until a commit finishes: prek takes unstaged edits out of the working tree while the hooks run, and an edit saved in that time can be lost for good. If a commit was killed and unstaged edits are missing, restore them with `git apply ~/.cache/prek/patches/<file>.patch`.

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

- Every subpackage has example tests in `example_*_test.go`, in the external `<pkg>_test` package.
- Edge cases (nil and empty input, early stop, panics) go in `*_test.go` next to the file they test, in the same external package.
- The root package is documentation only and has no tests.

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

- `.github/workflows/check.yml`: `make check` on pull requests and `main` (the `main` run fills the Go cache that pull requests read)
- `.github/workflows/coverage.yml`: `make cover` and Codecov upload on pull requests, `main` and `v*` tags (needs the `CODECOV_TOKEN` secret)
- `.github/workflows/codeql.yml`: CodeQL analysis for Go and the workflow files
- `.github/workflows/verify-lockfile.yml`: `actions.lock` verification on pull requests and `main`

After changing any `uses:`, or adding or renaming a workflow, run `gh actions-lock` and commit `.github/workflows/actions.lock`; never edit that file by hand. It needs `gh auth login`. The dev container installs it; elsewhere, run `gh extension install github/gh-actions-lock` once.

Dependabot (`.github/dependabot.yml`) opens monthly pull requests for action updates: one for all minor and patch updates, and one for each major update. Each also updates `actions.lock`.

It also updates the devcontainer features (with `devcontainer-lock.json`).

Install the tools that hooks need with mise, so that CI caches them. CI does not cache remote hook repositories.

Before opening or updating a PR, run the same check as CI, even if the git hooks passed. The hooks lint only the files changed in each commit; CI lints every file changed in the PR.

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
- Use `crypto/rand` for anything that must be unpredictable (tokens, keys, IDs). Elsewhere `math/rand/v2` is fine, with a `//nolint:gosec` that says why (see `util/random.go`).

## Agent-Specific Guidance

When modifying this repository:

1. Prefer the smallest API-compatible change.
2. Preserve package boundaries and naming conventions (`*x` helper packages).
3. Keep helper functions generic and dependency-light.
4. If adding new helper families, place them in a focused subpackage rather than expanding unrelated files.
5. Update this file when commands, CI, or tooling expectations change.
