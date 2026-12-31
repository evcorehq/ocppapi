# AGENTS.md

This file is for people and coding agents who change `ocppapi`. It lists
the tools you need, the commands to run and the rules of the project.
[CONTRIBUTING.md](CONTRIBUTING.md) explains the pull request process.

## What this repository is

`ocppapi` holds the API contracts of the evcore OCPP engine: the protos and
the Go code generated from them.

It holds:

- The gateway contract: the messages between the OCPP-J gateway and the
  core. The queue that carries them belongs to the programs:
  [`ocppgateway`](https://github.com/evcorehq/ocppgateway) and
  [`ocpp`](https://github.com/evcorehq/ocpp).
- The Administration, Command, Events and Data APIs, each one API for every
  OCPP version. The servers belong to the core,
  [`ocpp`](https://github.com/evcorehq/ocpp).
- The Decider API of each OCPP version. The server belongs to the CSMS, for
  example [`tcsms`](https://github.com/evcorehq/tcsms).
- `translate`: the translation of a request of the Command API into the OCPP
  version of the station, and of its answer back.
- `specjson`: the JSON of the APIs, with the values of the spec.

**The spec always wins.** Each rule of `translate` cites the text of the spec
that it follows. When the spec of a version cannot express a field or a value,
refuse it and name the field. Do not guess, and do not add a status that the
station did not send. The one name that is not of the spec, `Immediate` for
`Soft` in OCPP 1.6, is in the comments of the API.

Put no other logic here: no server, no client wrapper, no validation of the
rules inside one version, no OCPP-J parsing. OCPP-J parsing belongs to
`ocpp16j`, `ocpp201j` and `ocpp21j`; the OCPP types and messages belong to the
primitive libraries. This module imports no other evcorehq module.

The `.pb.go` and `.pb.gw.go` files, `openapi/ocppapi.json`,
`asyncapi/ocppapi.json` and `mcp/tools.json` are generated from `proto/`.
Change the proto, run `make proto` and commit both. The REST path of each RPC
is in `proto/http.yaml`, not in the proto.

## Terminology

The code uses the words of the OCPP spec. Reading the code should feel like
reading the spec.

| Spec term | Meaning |
| --- | --- |
| Charging station, station | The charge point (1.6) or charging station (2.x) at the other end of the WebSocket |
| Station id | The charging station identity: the last segment of the connection URL (OCPP-J section 3.1.1) |
| Subprotocol | The OCPP version the WebSocket uses, for example `ocpp1.6` (OCPP-J section 3.1.2) |
| CSMS | The Charging Station Management System (Central System in 1.6). The engine is its OCPP side |
| Gateway | The program that holds the station sockets and moves raw text. It never parses OCPP |
| Core | The program that runs the OCPP sessions. It opens no WebSocket |
| Decider | The gRPC service that the CSMS implements to give the business answers |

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
- For `make test-integration` and `make test-coverage`: Docker. The
  integration tests start PostgreSQL 19 with Testcontainers
  (docs/testing.md section 5).
- For `make proto` and `make proto-check`: nothing more. `make proto-tools`
  installs buf and the protoc plugins, at the versions the Makefile pins,
  into `./bin`.

`make api-diff`, `make release-check`, `make test-coverage` and
`make lint-levels` download their tools with `go run`.

## Commands

The `Makefile` is the same in every Go repository of the engine, plus the
proto targets at its end, which only `ocppapi` has.

| Command | What it does |
| --- | --- |
| `make build` | Compile every package, and every command under `./cmd` into `bin/` |
| `make test` | Coverage run of every level, then the fuzzers |
| `make check` | Lint, unit, functional and integration tests, and build: what CI checks |
| `make test-unit` | Unit tests only (`*_test.go`, `-tags=unit`) |
| `make test-functional` | Functional tests only (`*_functional_test.go`, `-tags=functional`) |
| `make test-integration` | Integration tests only (`*_integration_test.go`, `-tags=integration`), on PostgreSQL 19 in Docker |
| `make test-race` | Every level with the race detector |
| `make test-coverage` | Every level under `-race`, each package held to its floor (90%, `cmd/*` 50%) |
| `make test-coverage-html` | The coverage report, in `reports/coverage.html` |
| `make test-example` | The `Example` functions |
| `make test-fuzz` | Each fuzz target for `FUZZ_TIME` (default `100000x`, inputs) |
| `make test-bench` | Benchmarks, saved to `reports/bench.txt` |
| `make test-scripts` | The bats tests of the shell scripts (`scripts/*.bats`). Needs bats 1.13.0 |
| `make lint` | golangci-lint, go vet (also with `GOARCH=386`) and the test-levels check. It fails on any finding |
| `make lint-levels` | The test-levels check alone (docs/testing.md section 4) |
| `make lint-md` | markdownlint on every Markdown file. It fails on any finding |
| `make readmes` | Write the README of each package inside the module from its Go comments and examples |
| `make lint-readmes` | Check that those READMEs are up to date |
| `make format` | Format the code |
| `make proto` | Lint the protos and generate the Go code, the API documents and the MCP tools |
| `make proto-check` | Lint the protos, check the generated code is up to date, and run `buf breaking` against `PROTO_BASE` |
| `make site` | Write the website of the APIs into `bin/site` |
| `make api-diff` | Exported API changes compared with `origin/main` |
| `make release-check` | Exported API changes since the latest release, and the suggested next version |

## Rules

- **Stable rules are locked.** The check "Engine / Strictness" runs the rules of
  the OCPP spec in `strict/` of `ocpp-conformance` against the engine with this
  change. When a rule fails, correct the code. Never edit, skip or delete a
  stable rule, never change `strict/stable.lock`, and never run
  `scripts/strict.sh sign` or `remove`. If the rule looks wrong, stop and show
  the maintainer the text of the spec
  ([strict.md](https://github.com/evcorehq/ocpp-conformance/blob/main/docs/strict.md)).
- **Tests follow [docs/testing.md](docs/testing.md).** Each test file has
  one level, set by its name and build constraint; a change adds the tests
  its section 3 asks for.
- **Spec first.** Every OCPP rule cites its section, table, requirement id
  or errata item. When the code and the spec differ, the spec wins. The spec
  source is the repository `aasanchez/ocpp.md` (`OCPP16.md`, `OCPP201.md`,
  `OCPP21.md`).
- **Tie-breaker.** When the spec is not conclusive, follow EVerest
  (libocpp) and cite it.
- **Standard library first.** An outside module comes in only when the plan
  lists it. Add it to `depguard` in `golangci.yml` and to the "Dependencies"
  table of the README, with its reason. Logging is `log/slog`. Tests use
  `testing` only: no testify.
- **One way imports.** Pieces import from the low pieces up to the two
  programs. No piece imports `ocppgateway` or `evcorehq/ocpp`.
- **Domain code is pure.** Domain packages import only the OCPP primitive
  libraries. They know no SQL, no gRPC, no queue and no websocket. Stores,
  queues and APIs are ports, with adapters in their own sub-packages.
- **Report, do not decide.** A library returns errors. It never panics, logs
  or exits. Only a `main` package under `./cmd` logs and exits.
- **Minimal API.** Export only what a caller needs. Weigh every new exported
  name.
- **Definition of done.** A change updates the tests, examples, godoc,
  `doc.go`, README and a line under `Unreleased` in `CHANGELOG.md`, in the
  same pull request.
- **Package READMEs.** `make readmes` writes the README of every package
  below the module root. Change the package comment or the example, not the
  README.
- **Open points.** When the plan leaves a point open that changes an API,
  stored data or a certification result, write your reading as "Proposal"
  in the ADR or pull request. Do not settle it alone.
- **Generated code.** Files from sqlc or buf are generated: change the
  `.sql` or `.proto` source and generate them again. Do not edit them by
  hand. golangci-lint skips them. In this repository the generated Go
  code is the public API, so it sits at the import path of each contract,
  for example `gateway/gateway.pb.go`, and not in a `gen/` folder. So
  the coverage total of `make test` includes the `.pb.go` files and reads
  low. The coverage target counts hand-written code only.
- **Branches** follow [Conventional Branch](https://conventionalbranch.org/):
  `feature/`, `bugfix/`, `hotfix/`, `release/` or `chore/`, then a short
  description in lower case with hyphens.
- **Commits** follow [Conventional Commits](https://www.conventionalcommits.org/).
  Mark a breaking change with `type!:` or a `BREAKING CHANGE:` footer.
- **No AI attribution** in commits, pull requests, issues, reviews or code
  comments.
- **Plain language** (ISO 24495-1) in docs, godoc and error text: lead with
  the point, short sentences, active voice.
