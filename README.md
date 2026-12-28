# ocppapi

[![CI](https://github.com/evcorehq/ocppapi/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocppapi/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocppapi.svg)](https://pkg.go.dev/github.com/evcorehq/ocppapi)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocppapi?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`ocppapi` holds the API contracts of the evcore OCPP engine: the protos and
the Go code generated from them.

**Read the APIs on the website: <https://evcorehq.github.io/ocppapi/>.**

> **Status:** in development, before v1.0.0. The API can change in any
> version, so pin the one that you use.
> [CHANGELOG.md](CHANGELOG.md) lists each change.

## Overview

The evcore engine is a pure OCPP engine for the CSMS side. It is not a CSMS.
A CSMS, a gateway or any other program talks to the engine through the
contracts in this module, and needs nothing else from it. The small CSMS
[`tcsms`](https://github.com/evcorehq/tcsms) imports only
this module, to prove that the contracts are enough.

The APIs are defined in proto and served over gRPC, with REST through
grpc-gateway (plan decision D5). The Command API uses the message names of
each spec (D4). The Decider is a gRPC service that the CSMS implements (D7).
The gateway contract travels through a queue, not through gRPC.

| It does | It never does |
| --- | --- |
| Define the contracts in proto, with a doc comment on every message and field | Run a server, a client or a queue: the engine, the gateway and the CSMS do |
| Ship the generated Go code, so a consumer needs no code generator | Parse or validate OCPP: the primitive libraries and `ocpp16j`, `ocpp201j`, `ocpp21j` do |
| Guard the protos with `buf lint` and `buf breaking` in CI | Share a type between OCPP versions: each version has its own APIs |

`ocppapi` is one piece of the evcore OCPP engine. Every piece can be used
alone, by any project.

## Contracts

Each contract is its own Go package. The packages of the APIs that later
milestones build hold only their package comment today.

| Package | Contract | Milestone |
| --- | --- | --- |
| [`gateway`](gateway) | Gateway contract: Connect, ConnectResult, Frame, FrameHandled, Send, Closed, Close | M0 (proto), M1 (in use) |
| [`ocpp16/command`](ocpp16/command), [`ocpp16/events`](ocpp16/events), [`ocpp16/decider`](ocpp16/decider) | OCPP 1.6 Command, Events and Decider APIs | M1 |
| [`ocpp16/types`](ocpp16/types) | OCPP 1.6 data types that those APIs share (chapter 7) | M1 |
| [`ocpp16/data`](ocpp16/data) | OCPP 1.6 Data API | M2 |
| [`admin`](admin) | Administration API | M2 |
| [`openapi`](openapi) | OpenAPI 3.1 document of the REST API | M2 |
| [`mcp`](mcp) | MCP tool definitions of the Administration, Command and Data APIs | M2 |
| [`ocpp201/command`](ocpp201/command), [`ocpp201/events`](ocpp201/events), [`ocpp201/data`](ocpp201/data), [`ocpp201/decider`](ocpp201/decider) | OCPP 2.0.1 Command, Events, Data and Decider APIs | M4 |
| [`ocpp201/messages`](ocpp201/messages), [`ocpp201/types`](ocpp201/types) | OCPP 2.0.1 messages that a Charging Station starts, and datatypes | M4 |
| [`ocpp21/command`](ocpp21/command), [`ocpp21/events`](ocpp21/events), [`ocpp21/data`](ocpp21/data), [`ocpp21/decider`](ocpp21/decider) | OCPP 2.1 Command, Events, Data and Decider APIs | M5 |
| [`ocpp21/messages`](ocpp21/messages), [`ocpp21/types`](ocpp21/types) | OCPP 2.1 messages that a Charging Station starts, and datatypes | M5 |

The folder [`asyncapi`](asyncapi) holds the AsyncAPI document of the gateway
contract.

The REST code, the OpenAPI and AsyncAPI documents, the MCP tool definitions and
the website are generated from the same protos, so they cannot drift apart from
the gRPC API.

## The gateway contract

The OCPP-J gateway holds the charging station sockets and moves raw text
only. The core runs the OCPP sessions and decides everything. They talk
through seven messages:

| Gateway to core | Core to gateway |
| --- | --- |
| `Connect`: a station asks to open a WebSocket | `ConnectResult`: complete (`Accepted`) or refuse (`Refused`) the upgrade |
| `Frame`: a frame the station sent, with its number and the time the gateway read it | `Send`: a frame to send to the station |
| | `FrameHandled`: the core is done with a `Frame` |
| `Closed`: the socket closed | `Close`: close the socket |

A `GatewayMessage` carries one message from the gateway to the core, and a
`CoreMessage` one from the core to the gateway. Both carry the slug of the
operator, the station id, the connection id and the gateway node id. A
`GatewayMessage` also carries the agreed subprotocol, so a core with no record
for a station can rebuild the link from any message. A message for a
connection other than the station's current one is dropped. Both can also
carry a `traceparent` (W3C Trace Context), so one trace follows a message
through both programs. Each gateway node also sends a
`NodeHeartbeat` every 10 seconds. Connection ids and boot ids are UUIDs of
version 7.

The messages travel through [ocppqueue](https://github.com/evcorehq/ocppqueue).
The operator of the engine chooses the queue server. All core instances read the
destination `CoreDestination`, whose messages are a `CoreInput`. Each run of a
gateway node reads its own `NodeDestination`, whose messages are a `CoreMessage`.
`StationKey` keeps the messages of a station in order. Delivery is at least once,
so a receiver applies a repeated message only once. The proto is
[`proto/ocppapi/gateway/v1/gateway.proto`](proto/ocppapi/gateway/v1/gateway.proto).
The rules of the link, including what happens when the core or the queue is
away, are in
[ADR 0030](https://github.com/evcorehq/ocpp/blob/main/docs/adr/0030-gateway-link-recovery-and-contract.md)
of the engine.

## The Administration API

`ocppapi.admin.v1.AdministrationService` manages the stations that may
connect. The engine serves it, for every OCPP version.

| Operation | What it does |
| --- | --- |
| `CreateStation` | Add a station with its security profile and its password. The engine can make the password |
| `GetStation`, `ListStations` | Read the stations |
| `SetSecurityProfile` | Change the security profile by hand |
| `SetAuthorizationKey` | Change the password by hand |
| `SetCertificateSubject` | Change the serial number and the organization that the certificate of a station must hold, for security profile 3 |
| `DeleteStation` | Remove a station; its history stays, without personal data |

The engine keeps only a salted hash of each password, so it returns a
password once, when it makes it.

`ocppapi.admin.v1.OperatorService` manages the operators, the companies that
run the stations
([ADR 0040](https://github.com/evcorehq/ocpp/blob/main/docs/adr/0040-operators.md)
of the engine). Only the API token of the default operator may call it.

| Operation | What it does |
| --- | --- |
| `CreateOperator` | Add an operator with its name, its slug and its Decider. The engine makes its API token |
| `GetOperator`, `ListOperators` | Read the operators |
| `RenameOperator` | Change the name; the slug stays |
| `SetOperatorDecider` | Change the address of the Decider |
| `ReplaceOperatorToken` | Make a new API token; the old one stops working |
| `DeleteOperator` | Remove an operator without stations |

The engine keeps only a hash of each token, so it returns a token once.

## REST

The engine serves the same APIs as REST, through grpc-gateway. The paths are
in [`proto/http.yaml`](proto/http.yaml):

| Path | API |
| --- | --- |
| `/v1/stations`, `/v1/stations/{station_id}`, and below it `/security-profile`, `/authorization-key` and `/certificate-subject` | Administration |
| `/v1/operators`, `/v1/operators/{operator_id}`, and below it `/name`, `/decider` and `/token` | Administration, operators |
| `POST /v1/stations/{station_id}/ocpp16/{operation}`, for example `.../ocpp16/Reset` | OCPP 1.6 Command |
| `GET /v1/stations/{station_id}/ocpp16`, and below it `/transactions` and `/transactions/{transaction_id}` | OCPP 1.6 Data |
| `GET /v1/ocpp16/events` | OCPP 1.6 Events, as a stream of JSON objects |
| `POST /v1/stations/{station_id}/ocpp201/{message}`, for example `.../ocpp201/Reset` | OCPP 2.0.1 Command |
| `GET /v1/stations/{station_id}/ocpp201`, and below it `/variables`, `/transactions` and `/transactions/{transaction_id}` | OCPP 2.0.1 Data |
| `GET /v1/ocpp201/events` | OCPP 2.0.1 Events, as a stream of JSON objects |
| `POST /v1/stations/{station_id}/ocpp21/{message}`, for example `.../ocpp21/Reset` | OCPP 2.1 Command |
| `GET /v1/stations/{station_id}/ocpp21`, and below it `/variables`, `/transactions` and `/transactions/{transaction_id}` | OCPP 2.1 Data |
| `GET /v1/ocpp21/events` | OCPP 2.1 Events, as a stream of JSON objects |

[`openapi/ocppapi.json`](openapi/ocppapi.json) describes them (OpenAPI 3.1), and
package `openapi` gives it to a program. The
[website](https://evcorehq.github.io/ocppapi/rest.html) shows it.

The id of an operation is the name of its MCP tool, for example `ocpp16_Reset`.
To make a Go client with openapi-generator, add
`--additional-properties=enumClassPrefix=true`: some enumerations of two OCPP
versions have the same value names.

## MCP tools

An AI agent operates the engine through the
[Model Context Protocol](https://modelcontextprotocol.io). Package
[`mcp`](mcp) defines one tool for each operation of the Administration API and
of the Command and Data APIs, for example `ListStations` and
`ocpp16_RemoteStartTransaction`. The comments of the protos describe each tool
and each argument, and the arguments are the JSON form of the request. A tool
that changes nothing is marked read-only. The engine serves the tools; the
plugin [`internal/protoc-gen-mcp`](internal/protoc-gen-mcp) generates them.

## The OCPP 1.6 APIs

The APIs of OCPP 1.6 use the spec's operation and field names (ADR 0015 in
`evcorehq/ocpp`). The JSON names of the fields are the spec's names, so the
REST API reads like the spec.

| Service | Who serves it | Operations |
| --- | --- | --- |
| `ocpp16.command.v1.CommandService` | The engine | One RPC per operation that the Central System starts: CancelReservation, ChangeAvailability, ChangeConfiguration, ClearCache, ClearChargingProfile, DataTransfer, GetCompositeSchedule, GetConfiguration, GetDiagnostics, GetLocalListVersion, RemoteStartTransaction, RemoteStopTransaction, ReserveNow, Reset, SendLocalList, SetChargingProfile, TriggerMessage, UnlockConnector, UpdateFirmware, and of the Security Whitepaper CertificateSigned, DeleteCertificate, ExtendedTriggerMessage, GetInstalledCertificateIds, GetLog, InstallCertificate, SignedUpdateFirmware |
| `ocpp16.events.v1.EventsService` | The engine | `Subscribe`: a stream of what the Charge Points reported, at least once |
| `ocpp16.data.v1.DataService` | The engine | GetChargePoint, GetTransaction, ListTransactions: the last boot, the last status and meter value of each connector, and the transactions |
| `ocpp16.decider.v1.DeciderService` | The CSMS | BootNotification, Authorize, StartTransaction, StopTransaction, DataTransfer, SignCertificate: the business answers |

A decimal of the spec is a string, never a float. A dateTime is a
`google.protobuf.Timestamp`. The zero value of every enum is `UNSPECIFIED`,
which is never a spec value. The engine checks every value against the spec
with `ocpp16types` and `ocpp16messages`; the protos describe shape only.

## The OCPP 2.0.1 APIs

The APIs of OCPP 2.0.1 follow the same rules. They cover the messages of every
certification profile of OCPP 2.0.1: Core, Advanced Security, Smart Charging
and ISO 15118 Support, and the messages about external charging limits (use
cases K12 to K14). A test compares every message, field and enumeration with
the JSON schemas of the spec (Part 3).

| Service | Who serves it | Operations |
| --- | --- | --- |
| `ocpp201.command.v1.CommandService` | The engine | One RPC per message that the CSMS starts, for example GetBaseReport, RequestStartTransaction and SetVariables |
| `ocpp201.events.v1.EventsService` | The engine | `Subscribe`: a stream of what the Charging Stations reported, at least once |
| `ocpp201.data.v1.DataService` | The engine | GetChargingStation, GetTransaction, ListTransactions, ListVariables: the last boot, the last status of each connector, the device model and the transactions |
| `ocpp201.decider.v1.DeciderService` | The CSMS | Authorize, BootNotification, DataTransfer, Get15118EVCertificate, GetCertificateStatus, NotifyEVChargingNeeds, NotifyEVChargingSchedule, SignCertificate, TransactionEvent: the business answers |

Two options of `ocpp201/types` tie the protos to the JSON of the spec:
`spec_value` holds the spec value of an enum value, and `encoding` marks a
string that holds a decimal or JSON text.

## The OCPP 2.1 APIs

The APIs of OCPP 2.1 (`ocpp21/...`) have the same services and the same rules
as those of OCPP 2.0.1. They cover the messages of every certification
profile of OCPP 2.1: Core, Advanced Security, Smart Charging, ISO 15118
Support, Bidirectional Power Transfer and DER Control.

The Decider also answers Get15118EVCertificate, GetCertificateStatus,
NotifyEVChargingNeeds, NotifyEVChargingSchedule, NotifySettlement,
OpenPeriodicEventStream, PullDynamicScheduleUpdate and VatNumberValidation.
NotifyPeriodicEventStream is a SEND message, which has no answer: the CSMS gets
it from the Events API.

An enumeration that OCPP 2.1 opens to other values, such as the type of an
idToken, is a string. The packages share no type with `ocpp201/...`.

## Requirements

- Go 1.26 or later.
- To change a proto: nothing more. `make proto-tools` installs buf and the
  protoc plugins, at the versions the Makefile pins, into `./bin`.

## Install

```sh
go get github.com/evcorehq/ocppapi
```

## Usage

A gateway node tells the core that a station asks to connect:

```go
msg := &gateway.GatewayMessage{
    StationId:    "CP001",
    ConnectionId: "019b4a3c-5e10-7c2a-9f3e-1d2c3b4a5f60",
    GatewayId:    "gw-1",
    BootId:       "019b4a3c-0000-7c2a-9f3e-1d2c3b4a5f60",
    Body: &gateway.GatewayMessage_Connect{
        Connect: &gateway.Connect{
            Subprotocols: []string{"ocpp1.6"},
        },
    },
}

body, err := proto.Marshal(&gateway.CoreInput{
    Body: &gateway.CoreInput_GatewayMessage{GatewayMessage: msg},
})

err = queue.Publish(ctx, gateway.CoreDestination, ocppqueue.Message{
    Key:  gateway.StationKey(msg.GetOperatorSlug(), msg.GetStationId()),
    Body: body,
})
```

The package examples on pkg.go.dev show the other messages.

## Change a proto

1. Edit the `.proto` file under [`proto/`](proto). Give a new RPC a path in
   [`proto/http.yaml`](proto/http.yaml).
2. Run `make proto`. It lints the protos and generates the Go code, the
   OpenAPI and AsyncAPI documents and the MCP tools.
3. Commit the proto and the generated code together.

`make site` writes the website into `bin/site`. A merge to `main` publishes it.

CI runs `make proto-check`: `buf lint`, a check that the generated code is
up to date, and `buf breaking` against the base of the pull request.

## Dependencies

The standard library comes first. This module uses only these outside
modules:

| Module | Why |
| --- | --- |
| `google.golang.org/protobuf` | The runtime of the generated Go code (plan decision D5) |
| `google.golang.org/grpc` | The runtime of the generated gRPC services (plan decision D5) |
| `github.com/grpc-ecosystem/grpc-gateway/v2` | The runtime of the generated REST code (plan decision D5) |

buf and the protoc plugins are build tools, not dependencies.

## Documentation

- [The website](https://evcorehq.github.io/ocppapi/): the REST API, the gRPC
  APIs, the gateway queue and the MCP tools.
- [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi): the API
  reference and the runnable examples.
- [docs/](docs/README.md): design notes and architecture decision records.
- [docs/testing.md](docs/testing.md): the testing policy: the test
  levels, what a change owes, and how to run each level.
- [AGENTS.md](AGENTS.md): the commands and rules for people and coding
  agents who change this repository.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). By opening a pull request you accept
the [Contributor License Agreement](CLA.md).

## License

[MIT](LICENSE), copyright Alexis Sánchez.
