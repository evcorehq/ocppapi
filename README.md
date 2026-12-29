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
grpc-gateway (plan decision D5). The Command, Events and Data APIs are the same
for every OCPP version: the caller never says which version a station speaks.
The Decider is a gRPC service that the CSMS implements (D7).
The gateway contract travels through a queue, not through gRPC.

| It does | It never does |
| --- | --- |
| Define the contracts in proto, with a doc comment on every message and field | Run a server, a client or a queue: the engine, the gateway and the CSMS do |
| Ship the generated Go code, so a consumer needs no code generator | Parse or validate OCPP: the primitive libraries and `ocpp16j`, `ocpp201j`, `ocpp21j` do |
| Translate a request of the Command API into the OCPP version of the station, as the text of the spec says | Guess: what a version cannot express is refused, and the error names the field |
| Guard the protos with `buf lint` and `buf breaking` in CI | Translate a report: the CSMS gets it in the form of the version of the station |

`ocppapi` is one piece of the evcore OCPP engine. Every piece can be used
alone, by any project.

## Contracts

Each contract is its own Go package.

| Package | Contract |
| --- | --- |
| [`command`](command) | Command API: send a message to a station of any OCPP version |
| [`events`](events) | Events API: what the stations reported, as a stream |
| [`data`](data) | Data API: the state, the transactions and the device model |
| [`admin`](admin) | Administration API: stations and operators |
| [`ocpp16/decider`](ocpp16/decider), [`ocpp201/decider`](ocpp201/decider), [`ocpp21/decider`](ocpp21/decider) | Decider API of each version, which the CSMS serves |
| [`gateway`](gateway) | Gateway contract: Connect, ConnectResult, Frame, FrameHandled, Send, Closed, Close |
| [`openapi`](openapi) | OpenAPI 3.1 document of the REST API |
| [`mcp`](mcp) | MCP tool definitions of the Administration, Command and Data APIs |

These packages hold the messages of one OCPP version:

| Package | Content |
| --- | --- |
| [`ocpp16/types`](ocpp16/types), [`ocpp201/types`](ocpp201/types), [`ocpp21/types`](ocpp21/types) | The datatypes of the spec |
| [`ocpp201/messages`](ocpp201/messages), [`ocpp21/messages`](ocpp21/messages) | The messages that a Charging Station starts |
| [`ocpp16/events`](ocpp16/events), [`ocpp201/events`](ocpp201/events), [`ocpp21/events`](ocpp21/events) | The events of a station |
| [`ocpp16/data`](ocpp16/data), [`ocpp201/data`](ocpp201/data), [`ocpp21/data`](ocpp21/data) | The state and the transactions of a station |

Two packages hold code for the engine, and any program can use them:

| Package | What it does |
| --- | --- |
| [`translate`](translate) | Puts a request of the Command API in the form of the OCPP version of the station, and its answer in the form of the API |
| [`specjson`](specjson) | Writes and reads the messages of the APIs as the JSON of the spec |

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
| `POST /v1/stations/{station_id}/commands/{message}`, for example `.../commands/Reset` | Command |
| `GET /v1/stations/{station_id}/state`, `/variables`, `/transactions` and `/transactions/{transaction_id}` | Data |
| `GET /v1/events` | Events, as a stream of JSON objects |

A body is the JSON of the spec: the names and the values of OCPP 2.1, such as
`{"type":"OnIdle"}`, and a decimal is a number. A body with a field or a value
that the message does not have is refused.

[`openapi/ocppapi.json`](openapi/ocppapi.json) describes them (OpenAPI 3.1), and
package `openapi` gives it to a program. The
[website](https://evcorehq.github.io/ocppapi/rest.html) shows it.

The id of an operation is the name of its MCP tool, for example `Reset`.

## MCP tools

An AI agent operates the engine through the
[Model Context Protocol](https://modelcontextprotocol.io). Package
[`mcp`](mcp) defines one tool for each operation of the Administration API and
of the Command and Data APIs, for example `ListStations` and
`RequestStartTransaction`. The comments of the protos describe each tool
and each argument, and the arguments are the JSON form of the request. A tool
that changes nothing is marked read-only. The engine serves the tools; the
plugin [`internal/protoc-gen-mcp`](internal/protoc-gen-mcp) generates them.

## One API for every OCPP version

The engine knows the OCPP version of a station from its WebSocket connection
(OCPP-J, section 3.1.2). The CSMS sends the same request to every station:

```json
POST /v1/stations/CP001/commands/RequestStartTransaction

{
  "evseId": 1,
  "remoteStartId": 42,
  "idToken": {"idToken": "04E91C5A", "type": "ISO14443"}
}
```

A station of OCPP 1.6 gets a RemoteStartTransaction.req. The response shows it:

```json
{
  "status": "Accepted",
  "exchange": {
    "ocppVersion": "1.6",
    "action": "RemoteStartTransaction",
    "request": {"connectorId": 1, "idTag": "04E91C5A"},
    "response": {"status": "Accepted"},
    "omitted": ["idToken.type", "remoteStartId"]
  }
}
```

The spec decides each rule of the translation:

- A request has the names and the fields of OCPP 2.1. OCPP 2.0.1 has the same
  names, with fewer messages, fields and values.
- One request is one message to the station.
- A message, a field or a value that the version cannot express is refused. The
  error names it, and the station gets nothing.
- Four fields that OCPP 2.1 requires have no place in OCPP 1.6. The engine does
  not send them, and lists them in `omitted`: `remoteStartId`, the `id` of a
  charging schedule, the `type` of an idToken, and the `requestId` of an
  UpdateFirmware without a signature.
- The response holds only what the station said.
- ChangeConfiguration, GetConfiguration and GetDiagnostics are messages of OCPP
  1.6 only.
- `SignedFirmwareStatusNotification` in TriggerMessage is the
  `FirmwareStatusNotification` of ExtendedTriggerMessage, for OCPP 1.6 only.
- `Soft` and `Hard` are the reset types of OCPP 1.6. There, `Immediate` is
  another name of `Soft`. This name is not of the spec.

The comment of each message lists its versions and cites the sections of the
spec. The [website](https://evcorehq.github.io/ocppapi/) shows the comments, and
[ADR 0002](docs/adr/0002-one-api-for-every-version.md) has the reasons.

The engine does not translate a report. An event, the state and a transaction
have the fields of the version of the station, in a field `ocpp16`, `ocpp201`
or `ocpp21`.

| Service | Who serves it | Operations |
| --- | --- | --- |
| `command.v1.CommandService` | The engine | One RPC per message that the CSMS starts |
| `events.v1.EventsService` | The engine | `Subscribe`: a stream of what the stations reported, at least once |
| `data.v1.DataService` | The engine | GetState, GetTransaction, ListTransactions, ListVariables |

### Decider

The Decider gives the business answers. The engine calls it, and the CSMS serves
the service of each version that its stations speak:

| Service | Operations |
| --- | --- |
| `ocpp16.decider.v1.DeciderService` | BootNotification, Authorize, StartTransaction, StopTransaction, DataTransfer, SignCertificate |
| `ocpp201.decider.v1.DeciderService` | Authorize, BootNotification, DataTransfer, Get15118EVCertificate, GetCertificateStatus, NotifyEVChargingNeeds, NotifyEVChargingSchedule, SignCertificate, TransactionEvent |
| `ocpp21.decider.v1.DeciderService` | Those of OCPP 2.0.1, and GetCertificateChainStatus, NotifySettlement, OpenPeriodicEventStream, PullDynamicScheduleUpdate, VatNumberValidation |

### Values

In the protos, a decimal of the spec is a string, never a float, and a dateTime
is a `google.protobuf.Timestamp`. The zero value of every enumeration is
`UNSPECIFIED`, which is never a spec value. An enumeration that OCPP 2.1 opens to
other values, such as the type of an idToken, is a string. Two options tie a
proto to the JSON of the spec: `spec_value` holds the spec value of an
enumeration value, and `encoding` marks a string that holds a decimal or JSON
text.

A test compares every message, field and enumeration with the official JSON
schemas. The engine checks every value against the spec with the message
library of the version before it sends it.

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
