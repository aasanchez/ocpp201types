# AGENTS.md

This file is for people and coding agents who change `ocpp201types`. It lists
the tools you need, the commands to run and the rules of the project.
[CONTRIBUTING.md](CONTRIBUTING.md) explains the rules and the pull request
process.

## What this package is

`ocpp201types` holds the datatypes, the enumerations and the primitive
datatypes of OCPP 2.0.1 Edition 4, Part 2 (Specification), with the errata
sheet 2026-09. It holds nothing else:

- Messages and the rules of their fields (Part 2, Messages) belong to a
  future message library.
- JSON encoding, schemas at run time and other transport rules (Part 4,
  OCPP-J) belong to a future OCPP-J 2.0.1 library.
- OCPP 2.1 belongs to a separate library.

## Prerequisites

- Go 1.26 or later (the minimum in `go.mod`).
- `make` and `git`.
- For `make lint`: [golangci-lint](https://golangci-lint.run/) v2.15.0, the
  version CI pins. It runs staticcheck, so staticcheck needs no install of
  its own.
- For `make lint-md`: [Node.js](https://nodejs.org/), for `npx`. The target
  runs markdownlint-cli at the version that CI pins.
- For `make format`: [gci](https://github.com/daixiang0/gci),
  [gofumpt](https://github.com/mvdan/gofumpt),
  [golines](https://github.com/segmentio/golines) and
  [ripgrep](https://github.com/BurntSushi/ripgrep) (`rg`).

`make api-diff` and `make release-check` download their tools with `go run`.

## Commands

The `Makefile` is the same in `ocpp16types`, `ocpp16messages`, `ocpp16j`
and `ocpp201types`.

| Command | What it does |
| --- | --- |
| `make test` | Coverage run of every level, then the fuzzers |
| `make check` | Lint, unit and functional tests, and build: what CI checks |
| `make test-unit` | Unit tests only (`*_test.go`, `-tags=unit`) |
| `make test-functional` | Functional tests only (`*_functional_test.go`, `-tags=functional`) |
| `make test-race` | Every level with the race detector |
| `make test-coverage` | Every level under `-race`, each package held to its floor (90%) |
| `make test-example` | The `Example` functions |
| `make test-fuzz` | Each fuzz target for `FUZZ_TIME` (default 5s) |
| `make test-bench` | Benchmarks, saved to `reports/bench.txt` |
| `make test-scripts` | The bats tests of the shell scripts (`scripts/*.bats`). Needs bats 1.13.0 |
| `make lint` | golangci-lint, go vet (also with `GOARCH=386`) and the test-levels check. It fails on any finding |
| `make lint-levels` | The test-levels check alone (docs/testing.md section 4) |
| `make lint-md` | markdownlint on every Markdown file, with `.markdownlint.json`. It fails on any finding |
| `make format` | Format the code |
| `make api-diff` | Exported API changes compared with `origin/main` |
| `make release-check` | Exported API changes since the latest release, and the suggested next version |

## Rules

- **Spec first.** Every rule cites its section of OCPP 2.0.1 Edition 4,
  Part 2, or its errata item. When the code and the spec differ, the spec
  wins. The spec source is the repository `aasanchez/ocpp.md`: `OCPP201.md`
  and the PDFs and JSON schemas in `spec.d/2.0.1/`.
- **EVerest when the spec is not conclusive.** When the spec is silent or
  ambiguous, follow the choice of [EVerest](https://everest.github.io/)
  (`libocpp`, `everest-core`) and cite it in the pull request.
- **Minimal API.** Export only what the spec needs. Weigh every new exported
  name.
- **Report, do not decide.** Constructors return errors (`*ValidationError`
  that wraps `ErrEmptyValue` or `ErrInvalidValue`). The package never panics,
  logs or exits.
- **One pattern per kind of type.** Follow CONTRIBUTING.md, "Naming",
  "Errors" and "Godoc: cite the spec". `godoc_spec_test.go` checks the godoc.
- **Definition of done.** A change updates the tests, examples, godoc,
  doc.go, README and, for an API or rule change, a line under `Unreleased` in
  CHANGELOG.md, in the same pull request.
- **Branches** follow [Conventional Branch](https://conventionalbranch.org/):
  `feature/`, `bugfix/`, `hotfix/`, `release/` or `chore/`, then a short
  description in lower case with hyphens.
- **No AI attribution** in commits, pull requests, issues, reviews or code
  comments.
- **Plain language** (ISO 24495-1) in docs, godoc and error text.
