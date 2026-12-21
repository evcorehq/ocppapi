# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Features

- Add the gateway contract, package `gateway` (proto
  `ocppapi.gateway.v1`): the envelopes `GatewayMessage` and `CoreMessage`,
  keyed by station id and connection id, and the six messages `Connect`,
  `ConnectResult` (`Accepted` or `Refused`), `Frame`, `Send`, `Closed` and
  `Close`. It names no transport.
- Gateway contract, after ADR 0030 of the engine: both envelopes gain
  `gateway_id`, and `GatewayMessage` gains the agreed `subprotocol`.
  `Connect.gateway_id` is deprecated and left empty. Add `NodeHeartbeat`
  (`gateway_id`, `boot_id`). Connection ids and boot ids are UUIDs of
  version 7. An `Accepted` with an empty subprotocol alone makes the gateway
  close the socket; no `Close` follows.
- Add the placeholder packages `admin`, and `command`, `events`, `data` and
  `decider` under `ocpp16`, `ocpp201` and `ocpp21`. They hold no code yet.

### Build System

- Adopt the testing policy in [docs/testing.md](docs/testing.md): each test
  file has one level (unit, functional, integration or end-to-end) set by its
  name and build constraint. CI runs every level once under `-race`, holds
  each package to 90% coverage (`cmd/*` to 50%) and checks the level of each
  test file. New `make` targets: `check`, `test-unit`, `test-functional`,
  `test-integration`, `test-coverage-html`, `lint-levels`. `make test-all`,
  `make test-postgres`, the `postgres` CI job and the `race`, `fuzz`, `bench`
  and `postgres` build tags are gone. The generated `gateway` package is held
  to no floor.
  ([#6](https://github.com/evcorehq/ocppapi/pull/6))
- Add the shared tooling of the evcore Go repositories: CI (lint, tests with
  the race detector, API diff), Makefile, release script, docs layout,
  AGENTS.md and the license files.
- Add the buf setup: `buf.yaml`, `buf.gen.yaml`, `make proto` and
  `make proto-check`, and a CI job that runs `buf lint`, checks that the
  generated Go code is up to date, and runs `buf breaking` against the base
  commit.
- Restore the Dependency Review workflow: it checks the dependencies a pull
  request adds or changes, now that the dependency graph is on.
- Rename the PostgreSQL test setting `DATABASE_URL` to
  `OCPP_DATABASE_URL` in the Makefile and CI, the name the other evcore
  repositories use.
