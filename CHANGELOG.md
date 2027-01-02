# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Bug Fixes

- `specjson` reads a leap second in a local time, such as
  `2017-01-01T00:59:60+01:00`, as the last second of its minute. At the end of
  a month in the local time too, it stays the start of the next minute. It
  refuses a second 60 that is no leap second with its offset (RFC 3339, section
  5.7). Before, it refused the first and accepted the second.
  ([#74](https://github.com/evcorehq/ocppapi/issues/74))
- `specjson` keeps the hour of a `startSchedule` when `useLocalTime` is true. The
  spec says to disregard the offset then (OCPP 2.1 Part 2, Datatypes, section
  2.19; K01.FR.90). Before, `10:00:00+02:00` became 08:00:00 UTC, which is
  another local time.
  ([#72](https://github.com/evcorehq/ocppapi/issues/72))

### Documentation

- The testing guide names PostgreSQL 16, the oldest version that EVCore supports,
  in place of 19.

## [v0.10.2] - 2027-01-01

### Bug Fixes

- `specjson` reads a leap second with a fraction, such as `23:59:60.9Z`, as the
  start of the next second. It kept the fraction, so the message came after one
  that the station sent later.

## [v0.10.1] - 2026-12-31

### Bug Fixes

- `translate` reads the answer `null` as an answer without fields (OCPP-J 1.6,
  section 4.2.2; OCPP 2.1 Part 4, section 4.1.5). It was an error, so the caller
  of a command got INTERNAL.
- `translate` accepts a number that a float64 cannot hold, such as `1e400`. A
  decimal of OCPP has no such limit.
- `specjson` reads a leap second in a message of a station, such as
  `2016-12-31T23:59:60Z`, as the start of the next minute (RFC 3339, section
  5.7). It was an error, so the engine could not save a TransactionEvent with
  one (J02.FR.19).
- `translate` accepts `evse.id` 0 in a TriggerMessage for StatusNotification:
  the status of the Charge Point (OCPP 1.6, section 5.17).

### Documentation

- `GetCompositeSchedule` no longer says that the answer of an OCPP 1.6 station
  can have a `startSchedule`: that field "must be omitted" (errata v4.0, item
  3.57), and the engine refuses such an answer.
- The Command API says that `exchange` shows the values on the wire, and that
  the order of the fields and the digits of a number can differ.
- The Command API says that a time of the caller has at most 3 decimals for the
  seconds in OCPP 2.0.1 and 2.1 (Part 2, section 2.1.4).
- The error details of a `CallError` are `{}` when they are longer than 4 KiB.

### Build System

- Each pull request runs the strictness suite of `ocpp-conformance`: rules of the
  OCPP spec against the real engine, built with the change. `AGENTS.md` says what
  to do when a rule fails.
- CI keeps the Go modules and the compiled code between runs, and skips its jobs
  on `main` when a pull request passed with the same files.
- `govulncheck` runs in the Test job of a pull request. The Security workflow
  runs every Sunday only.
- By default, `make test-fuzz` runs each target for a number of inputs, not for
  a time. With a time, Go can fail when no input failed.

## [v0.10.0] - 2026-12-30

### Features

- `specjson.Unmarshal` also reads the messages of a station that the message
  library of its OCPP version accepted, for example into a
  `BootNotificationRequest` of `ocpp21/messages`. It stays strict with a request
  of a caller.

### Bug Fixes

- A dateTime of a station before the year 1, such as `0000-01-01T00:00:00Z`,
  gives `0001-01-01T00:00:00Z`, the first time that the APIs can hold. It was an
  error, so the caller of a command got INTERNAL for an answer of the station.
- `specjson.Unmarshal` reads each response and each event that `specjson.Marshal`
  wrote. It refused an answer with a name given twice or half of a surrogate
  pair, and an event of a station that was deleted, whose decimals are empty.

### Documentation

- UNAVAILABLE of the Command API does not always say that nothing was sent: gRPC
  gives a client the same code when the connection to the engine breaks.
- DEADLINE_EXCEEDED of the Command API does not say that the message was sent.
- `multiplier` of `UnitOfMeasureType` in OCPP 2.0.1 has the text of the errata
  2026-09, item 2.17.
- `CONTRIBUTING.md` says when the module path needs the major version, such as
  `/v2`.
- The Command API says that a command that waited for an earlier one until its
  time was over answers `UNAVAILABLE`, and that a trigger for a BootNotification
  of an accepted station of OCPP 1.6 answers `FAILED_PRECONDITION`.

### Tests

- The schema of `CallError` in the OpenAPI document has the texts of the proto,
  and no tool of the Command API is read-only.

### Build System

- `scripts/release.sh` also stops for an untracked file, and removes the local
  tag when a hook or a rule declines it at every push address of origin, so the
  release can run again.
- `make api-diff`, the check for a breaking change in CI and the annotations of
  CI handle a base without a `go.mod`, a long list of commits and a file name
  with a comma.

## [v0.9.0] - 2026-12-29

### ⚠ BREAKING CHANGES

- `SetOperatorDeciderRequest.decider_address` is `optional`: a pointer in Go. A
  request without it gets INVALID_ARGUMENT, and an empty text removes the
  Decider. Before, a caller that forgot the field removed the Decider.
- `specjson.Unmarshal` refuses a JSON object with two members of a oneof. Before,
  it kept only the last one.

### Features

- The Command API says when a command may have run. UNAVAILABLE: nothing was
  sent. DEADLINE_EXCEEDED: the CALL went out, and no answer came, also when the
  connection closed.
- The OpenAPI document has the schema of `CallError`, the detail of an ABORTED
  command, and the form of an error in the event stream.

### Bug Fixes

- `translate.Call.Response` takes each JSON answer that the library of the version
  accepted. In v0.8.0, a name given twice or half of a surrogate pair hid the
  answer of a command that had run.
- `translate.Call.Response` refuses text after the JSON object of an answer, and
  `null`. `translate.New` returns no CALL together with an error.
- `specjson.Marshal` leaves out a required decimal that is empty. Before, it
  returned an error, and one such event ended the event stream.
- The error of `specjson.Unmarshal` for a name given twice has the path of the
  field, for example `data[1].a`.
- The descriptions follow the spec and its errata:
  - `pctMaxDischargePower` is treated as required, and `t` is in seconds (OCPP
    2.1, errata 2026-09, items 2.28 and 2.29).
  - Lists have the text of the spec, not only their number of items. The values
    of the enumerations of OCPP 1.6 have a description. OCPP 2.0.1 has the texts
    of Edition 4.
  - FAILED_PRECONDITION tells what a station in status Pending and Rejected can
    get.
  - The Decider API lists what the engine checks in an answer, and says that a
    dateTime of OCPP 2.x has at most 3 decimals.
  - The Command API gives the lower limits of the older versions, and what a
    station of OCPP 1.6 does not get.
  - `SetSecurityProfile` to profile 1 or 2 needs a password.
- The OpenAPI document has no schema whose name is its whole description, has
  INTERNAL in its table of errors, and shows the error list of `/v1/events` on
  one level.

### Build System

- `make proto-check` always compares the messages that programs store or queue.
  No commit message can declare a break of them.
- `annotate-go-diagnostics.sh` reads a last line without a line break.
- `make test-fuzz` fails when a package does not compile. Before, it left out the
  fuzz targets of that package and passed.
- CI also shows the compile errors of `go vet` at their line in the pull request.

## [v0.8.0] - 2026-12-29

### ⚠ BREAKING CHANGES

- `specjson.Unmarshal` refuses an empty list. The spec does not allow an empty
  field (OCPP-J 2.1, section 4.1.5), and `ClearTariffs` with `"tariffIds": []`
  cleared every tariff (I10.FR.01). Leave the field out instead. The lists of
  GetConfiguration can still be empty (OCPP 1.6, section 5.8).
- `translate` refuses an idToken of type `NoAuthorization` for a station of OCPP
  1.6. RemoteStartTransaction needs an identifier (section 5.11), and the
  station got an empty `idTag`.
- `SetSecurityProfileRequest.security_profile` is `optional`: a pointer in Go. A
  server can tell that a caller forgot it. The value 0 lets a station connect
  without a password.
  A client that was built with v0.7.0 does not send the value 0, so it can no
  longer set profile 0: update it.
- `ocpp21/decider.DeciderServiceClient` and `DeciderServiceServer` have the method
  `GetCertificateChainStatus`.

### Features

- The Decider API of OCPP 2.1 has `GetCertificateChainStatus`: the revocation
  status of each certificate of a vehicle, from OCSP or a certificate revocation
  list (use case M07). It was the only message of the spec without an API.
- The OpenAPI document and the MCP tools say that a list of the spec has at least
  one item (`minItems`).
- Each value of an enumeration of OCPP 2.0.1 and 2.1 has the description of the
  spec. Before, 800 of them only repeated the name.

### Bug Fixes

- `debug_redact` is on every field that can hold a new password of a station: the
  value of ChangeConfiguration and SetVariables, the CALL in `Exchange` and in
  the messages of the gateway, and also `simPin` (A01.FR.09).
- The descriptions follow the spec and its errata, and what the engine does:
  - `gradient` and `softGradient` are a percentage of the power level per second,
    not seconds (OCPP 2.1, errata 2026-09, item 2.27).
  - `totalCost` of OCPP 2.0.1 holds the running cost when the eventType is
    Updated (Part 2, Messages, section 1.60.2).
  - The Command API can return INTERNAL: the answer of the station breaks the
    spec. The Events API ends a stream with INVALID_ARGUMENT or UNAVAILABLE.
  - With no Decider set, the engine answers a DataTransfer with
    `UnknownVendorId`, not with a CALLERROR.
  - The OpenAPI document and the MCP tools no longer describe a number as a
    decimal text.
  - The engine does not record the step from security profile 3 to 2. The station
    gets HTTP 401 until SetSecurityProfile sets profile 2.
  - `RelativePricePercentage` and `RenewableGenerationPercentage` of OCPP 2.1
    describe what their names say. The spec has the two texts exchanged; OCPP
    2.0.1 has them right. The energy of a cost dimension is in watt-hours.
  - With no answer of a Decider, the engine accepts a TransactionEvent with an
    idToken of type `NoAuthorization` (OCPP 2.0.1 and 2.1, C02.FR.02).
- `UpdateFirmwareResponse.status` and `CompositeScheduleType.scheduleStart` are
  no longer required in the published schemas. OCPP 1.6 does not have them in
  every answer.
- `specjson.Unmarshal` refuses a name that is twice in one object, half of a
  surrogate pair, a dateTime with an offset of 24 hours, and an integer field
  with a value such as 0.9999999999999999999999. It changed each one in silence.
- `translate.New` returns a `*FieldError` for a number that is no value of an
  enumeration, and for a charging schedule without periods on OCPP 1.6.

### Build System

- On macOS too, `make test-coverage` fails when a test fails, and
  `make test-bench` when a benchmark fails.
- `make proto-check` fails for a base commit that does not exist, and when buf
  itself fails. Both could pass before.

## [v0.7.0] - 2026-12-29

### ⚠ BREAKING CHANGES

- The JSON of the Administration API leaves out a message field that has no
  value, such as `certificateSubject`. It wrote `null` before.
- The packages `types` hold only the datatypes that a message of an API uses. 76
  others are gone: 64 of OCPP 2.0.1, 5 of OCPP 2.1 and 7 of OCPP 1.6, with the
  option `encoding` of OCPP 1.6. The Command API has them in `ocpp21/types` and
  in `command`.

### Features

- TriggerMessage takes `SignedFirmwareStatusNotification`, for OCPP 1.6 only:
  ExtendedTriggerMessage with FirmwareStatusNotification (Security Whitepaper,
  section 6.16).
- `CreateStationResponse` and `SetAuthorizationKeyResponse` have
  `basic_auth_password`: the password that the engine made, in the form of OCPP
  2.0.1 and 2.1 (Part 2, A00.FR.205). `authorization_key` holds the same
  password in the form of OCPP 1.6.

### Bug Fixes

- The comments of 16 fields have their `<`, `>` and `>=` back, for example
  "EvseId SHALL be > 0". The OpenAPI document and the MCP tools show them.
- A field that had no text of its own, or only that of its type, has the text
  of the spec tables (Part 2, Messages and Datatypes).
- The comments hold no AsciiDoc marks, such as ` + ` and `_limit_`.
- The OpenAPI document and the MCP tools no longer call `data` of DataTransfer
  "JSON text", because it is any JSON value there. The descriptions of
  `ControlModeEnumType`, `MobilityNeedsModeEnumType` and `TariffKindEnumType`
  no longer name UNSPECIFIED.
- `specjson.Marshal` returns an error for a decimal that is no number, a list
  with the value UNSPECIFIED and a dateTime outside the years 1 to 9999. It
  wrote JSON that no station takes.
- `specjson.Unmarshal` takes a dateTime with a small `t` or `z` (RFC 3339,
  section 5.6). It refuses a dateTime with a comma, one outside the years 1 to
  9999, and a text that is not UTF-8.
- `translate.New` refuses `data: null` of DataTransfer for an OCPP 1.6 station.
  It left the field out without a word.
- `translate.Call.Response` returns an error for a message that is no response
  of the Command API. It stopped the program.
- The passwords of a station have `debug_redact`, so a tool that prints a message
  can hide them (A01.FR.09): the Authorization header in the Gateway contract,
  and the basic authentication, APN and VPN passwords and the VPN key of
  SetNetworkProfile.
- The example of the Gateway contract sends a `CoreInput`, as the queue needs.
  The one of Authorize compares an idTag without case (OCPP 1.6, section 7.28).
- `make proto` deletes the Go code of a service or a proto that is gone.
  `make proto-check` accepts a change that is not committed yet.
- The website shows the introduction of the types of each OCPP version, gives
  the spec value of an enumeration more room, and names the type of an argument
  that takes any JSON value.
- The comments of the Administration API tell which password fits which OCPP
  version, and how a 2.0.1 or 2.1 station changes its password and its security
  profile.

## [v0.6.1] - 2026-12-29

### Bug Fixes

- The OpenAPI document names `http://localhost:8080` as the default server, and
  no longer `https://localhost:8080`: a new engine has no TLS certificate. Set
  the server variable `scheme` to `https` for an engine that has one.

## [v0.6.0] - 2026-12-29

### ⚠ BREAKING CHANGES

- One Command, one Events and one Data API serve every OCPP version. The
  packages `command`, `events` and `data` replace the services of
  `ocpp16`, `ocpp201` and `ocpp21`. The engine knows the version of a station
  from its WebSocket connection, so a caller never gives it.
- The REST paths have no version: `/v1/stations/{station_id}/commands/{message}`,
  `/state`, `/variables`, `/transactions` and `/v1/events`. 77 operations
  replace 144.
- The JSON of REST and MCP has the values of the spec, for example `OnIdle` and
  not `RESET_ENUM_TYPE_ON_IDLE`. A decimal is a number.
- A command that the version of the station does not have is
  `FAILED_PRECONDITION`. Before, it was `UNAVAILABLE`.
- `command.CommandServiceServer` and `command.CommandServiceClient` have a
  method for each new command.
- The operation ids and the MCP tools have no version: `Reset`, not
  `ocpp16_Reset`.
- `GetChargePoint` and `GetChargingStation` are now `GetState`.
- The fields `event_id`, `station_id` and `received_at` moved from the event of
  each version to the shared event. Events that the engine stored before stay
  readable.

### Features

- Package `translate` puts a request in the form of the OCPP version of the
  station, and the answer in the form of the API. Each rule follows the text of
  the spec. It refuses what a version cannot express, and names the field.
- The response of each command shows the CALL and the CALLRESULT as they went
  over the wire, in `exchange`.
- Package `specjson` writes and reads the messages of the APIs as the JSON of
  the spec. An integer can have the form `100.0` or `1e2`, as in the schemas.
- The CSMS can send `PublishFirmware` and `UnpublishFirmware` to a Local
  Controller (OCPP 2.0.1 and 2.1), and `NotifyWebPaymentStarted` (OCPP 2.1).
- The Events API reports `PublishFirmwareStatusNotification`, with which a Local
  Controller tells the progress of `PublishFirmware` (OCPP 2.0.1 and 2.1).
- On OCPP 1.6, `Immediate` is another name of the reset type `Soft`.

### Bug Fixes

- The website shows its whole menu on a phone. Before, half of the links were
  outside the screen.
- The REST page of the website has the colours of the other pages, also in dark
  mode.
- The website names each list of types after its service, and lists the services
  in a fixed order.

### Build System

- `make proto-check` accepts a breaking change of a proto when a commit declares
  it, as the API diff does.
- `scripts/release.sh` stops when the Full tests workflow did not pass for the
  files that it releases.
- The workflow Weekly is now Full tests, and Weekly Security is now Security.

## [v0.5.0] - 2026-12-28

### ⚠ BREAKING CHANGES

- `openapi.Document` returns OpenAPI 3.1, and no longer OpenAPI 2.0. The
  operation ids, the tags and the schemas have new names, so a client that is
  generated from the document gets new names too. The REST API does not change.

### Features

- The OpenAPI document gives each operation its own id, the name of its MCP
  tool, for example `ocpp16_Reset`. Before, the OCPP versions shared ids and
  tags, which OpenAPI forbids for ids. The document also states the API token,
  the required fields and the errors.
- `asyncapi/ocppapi.json` describes the gateway contract as AsyncAPI 3.1.
- The website <https://evcorehq.github.io/ocppapi/> shows the REST API, the gRPC
  APIs, the gateway queue and the MCP tools. `make site` writes it.

### Documentation

- `tcsms` replaces `reference-csms` as the example of a CSMS.

### Build System

- CI and the Weekly workflow run the tests on the latest stable Go only. The
  other CI jobs still compile the module with the minimum version in `go.mod`.
- CI runs the short checks in one job. The Weekly workflow runs on Sundays and on
  `release/` branches, not on each merge to `main`. The Dependency Review
  workflow is removed; `govulncheck` still checks each pull request.

## [v0.4.0] - 2026-12-28

### Documentation

- Each package has a README with its overview, its examples if it has any, and an
  index. `make readmes` writes them from the Go doc comments, and CI checks
  them.
- The module page lists the packages, tells which API to use for what, and
  shows how a CSMS connects.
- New examples for the Command, Events and Data APIs, the messages of OCPP
  2.0.1 and 2.1, the types of OCPP 1.6 and the OpenAPI document.

### Features

- Gateway contract, for the queue of evcorehq/ocppqueue (ADR 0043 in
  evcorehq/ocpp):
  - `CoreInput` is the body of every message to the core.
  - `Frame.number` and the new message `FrameHandled` tell the gateway which
    frames still wait at the core.
  - `GatewayMessage.boot_id` names the run of the gateway node, so the core
    answers to that run only.
  - `CoreDestination`, `NodeDestination`, `StationKey` and `NodeKey` name the
    destinations and the keys on the queue.

### Build System

- Dependabot looks for new versions on the first day of every other month, at
  00:00 UTC, and no longer every Monday.

## [v0.3.0] - 2026-12-28

### ⚠ BREAKING CHANGES

- `ocpp201/decider.DeciderServiceClient` has four new methods, one for each new
  RPC. Code that implements this interface must add them. A server that embeds
  `UnimplementedDeciderServiceServer` does not change.

### Features

- The ISO 15118 messages of OCPP 2.0.1. Decider API: Get15118EVCertificate,
  GetCertificateStatus, NotifyEVChargingNeeds and NotifyEVChargingSchedule.
  Events API: NotifyEVChargingNeeds and NotifyEVChargingSchedule, with the
  answers.

### Documentation

- Decider API of OCPP 2.1: without an answer of the CSMS, the engine answers
  Get15118EVCertificate with status Failed, not with a CALLERROR (ADR 0017 in
  evcorehq/ocpp).

## [v0.2.0] - 2026-12-26

### Features

- Events API of OCPP 2.1: the event `CallRefused`, as in OCPP 1.6 and 2.0.1. It
  tells the CSMS that the engine answered a CALL with a CALLERROR.
- Administration API: the new `OperatorService` manages the operators of the
  engine. An operator has an id, a name, a slug for its host name, a Decider
  and an API token.
- Gateway contract: `GatewayMessage` and `CoreMessage` have the new field
  `operator_slug`, because a station id is unique only for one operator. Empty
  means the operator `default`.

### Build System

- A release tag must have a signature of the maintainer again.
- `scripts/annotate-go-diagnostics.sh` also works with bash 3.2, the version of
  macOS. Its tests failed there, so `scripts/release.sh` stopped before the tag.

## [v0.1.0] - 2026-12-26

The first release. The API can change in any version before v1.0.0.

### ⚠ BREAKING CHANGES

- `ocpp201/command.CommandServiceClient` has four new methods, one for each new
  RPC. Code that implements this interface must add them. A server that embeds
  `UnimplementedCommandServiceServer` does not change.
- `ocpp21/command.CommandServiceClient` has eighteen new methods and
  `ocpp21/decider.DeciderServiceClient` has eight. Code that implements these
  interfaces must add them. A server that embeds the `Unimplemented` type does
  not change.
- `openapi/ocppapi.swagger.json` has new names for the schemas of OCPP 2.0.1,
  for example `ocppapiOcpp201TypesV1IdTokenType` instead of `v1IdTokenType`,
  because OCPP 2.1 has types with the same names. A client generated from the
  document gets new type names. The paths and the JSON do not change.
- `ocpp16/command.CommandServiceClient` has seventeen new methods, one for each
  new RPC. Code that implements this interface, such as a test double, must
  add them. A server that embeds `UnimplementedCommandServiceServer` does
  not change.
- `admin.AdministrationServiceClient` has the new method
  SetCertificateSubject. Code that implements this interface must add it.
- `ocpp16/decider.DeciderServiceClient` has the new method SignCertificate, in
  the same way. A CSMS that embeds `UnimplementedDeciderServiceServer` does
  not change: the engine then answers Rejected to the Charge Point.

### Features

- APIs of OCPP 2.0.1: the messages for smart charging. The Command API has the
  new RPCs ClearChargingProfile, GetChargingProfiles, GetCompositeSchedule and
  SetChargingProfile. The Events API has the new events ClearedChargingLimit,
  NotifyChargingLimit and ReportChargingProfiles.
- APIs of OCPP 2.1: the messages for tariffs and payments, periodic event
  streams, battery swap, smart charging, ISO 15118, bidirectional power transfer
  and DER control. The Command API has 18 new RPCs, the Decider API has 8, and the
  Events API has 14 new events. `NotifyPeriodicEventStream` is the event of a
  SEND message, so it has no answer.
- Events APIs of OCPP 1.6 and 2.0.1: the event `CallRefused`. It tells the CSMS
  that the engine answered a CALL with a CALLERROR, with the Action, the
  errorCode, the errorDescription and the payload as the station sent it.
- Gateway contract: `traceparent` in GatewayMessage and CoreMessage, the W3C
  trace context of the message. One trace can then follow a message through
  the gateway, the queue and the core. It is optional: without it, or with an
  invalid value, the receiver starts a new trace.
- Add the APIs of OCPP 2.1 for the messages that OCPP 2.0.1 uses in Core and
  Advanced Security: `ocpp21/command`, `ocpp21/events`, `ocpp21/data` and
  `ocpp21/decider`, over gRPC, REST and MCP. `ocpp21/messages` and
  `ocpp21/types` hold the messages and datatypes that they share. An
  enumeration that OCPP 2.1 opens to other values is a string.
- Add the APIs of OCPP 2.0.1 for the certification profiles Core and Advanced
  Security: `ocpp201/command`, `ocpp201/events`, `ocpp201/data` and
  `ocpp201/decider`, over gRPC, REST and MCP. `ocpp201/messages` and
  `ocpp201/types` hold the messages and datatypes that they share.
- Administration API: `basic_auth_password` in CreateStation and
  SetAuthorizationKey, the password of an OCPP 2.0.1 station as text.
- Certificate renewal of OCPP 1.6 (Security Whitepaper, use cases A02 and
  A03): the Command API has CertificateSigned and ExtendedTriggerMessage, and
  the Decider API has SignCertificate. The Command API now has every operation
  of the whitepaper.
- Administration API: a station has a `CertificateSubject`, the serial number
  and the organization that its certificate must hold in security profile 3.
  CreateStation takes it and SetCertificateSubject changes it.
- Command API of OCPP 1.6: add the Smart Charging operations
  ClearChargingProfile, GetCompositeSchedule and SetChargingProfile, with
  their types. The service now has every operation of chapter 5.
- Add the Data API of OCPP 1.6: `ocpp16/data` (proto
  `ocppapi.ocpp16.data.v1`) with `DataService`: GetChargePoint,
  GetTransaction and ListTransactions, over gRPC and REST.
- Add package `mcp`: the MCP tool definitions of the Administration API and
  of the OCPP 1.6 Command and Data APIs, generated from the protos.
- Add the Administration API: `admin` (proto `ocppapi.admin.v1`) with
  `AdministrationService`: CreateStation, GetStation, ListStations,
  SetSecurityProfile, SetAuthorizationKey and DeleteStation. DeleteStation
  keeps an anonymous history of the station.
- Add REST for the Administration API and the OCPP 1.6 Command and Events
  APIs: the grpc-gateway code (`Register...Handler`), and package `openapi`
  with the OpenAPI document. `proto/http.yaml` holds the paths.
- Command API of OCPP 1.6: add the operations DeleteCertificate,
  GetInstalledCertificateIds, GetLog, InstallCertificate and
  SignedUpdateFirmware of the Security Whitepaper, with their types.
- Events API of OCPP 1.6: add the events SecurityEventNotification,
  LogStatusNotification and SignedFirmwareStatusNotification.
- Command API of OCPP 1.6: add CancelReservation, GetDiagnostics,
  GetLocalListVersion, ReserveNow, SendLocalList, TriggerMessage and
  UpdateFirmware, with their types.
- Events API of OCPP 1.6: add the events DiagnosticsStatusNotification and
  FirmwareStatusNotification.
- Add the OCPP 1.6 Command, Events and Decider APIs, with the data types they
  share:
  - `ocpp16/command` (proto `ocppapi.ocpp16.command.v1`): `CommandService`,
    one RPC per Core operation that the Central System starts
    (ChangeAvailability, ChangeConfiguration, ClearCache, DataTransfer,
    GetConfiguration, RemoteStartTransaction, RemoteStopTransaction, Reset,
    UnlockConnector), and `CallError`, the detail of a station's CALLERROR.
  - `ocpp16/events` (proto `ocppapi.ocpp16.events.v1`): `EventsService`
    with `Subscribe`, a stream of `Event` (Connected, Disconnected,
    BootNotification, StatusNotification, StartTransaction, MeterValues,
    StopTransaction, DataTransfer), delivered at least once and resumed by
    `after_event_id`.
  - `ocpp16/decider` (proto `ocppapi.ocpp16.decider.v1`): `DeciderService`,
    which the CSMS implements: BootNotification, Authorize,
    StartTransaction, StopTransaction and DataTransfer.
  - `ocpp16/types` (proto `ocppapi.ocpp16.types.v1`): IdTagInfo,
    ChargingProfile, ChargingSchedule, MeterValue, SampledValue and the
    enumerations of OCPP 1.6 chapter 7 that the APIs use.
- Add `google.golang.org/grpc` as a dependency, for the generated services.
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
- Gateway contract: `Frame` gains `received_at`, the time the gateway read
  the frame. The core uses it as the time of receipt (OCPP 1.6 section 6.47),
  so a frame that waited in the queue keeps its real time.
- Add the placeholder packages `admin`, and `command`, `events`, `data` and
  `decider` under `ocpp16`, `ocpp201` and `ocpp21`. They hold no code yet.

### Build System

- A release tag needs no signature for now.
- Add bats tests of the release scripts (`scripts/*.bats`, from the shared
  template), the `make test-scripts` target and the CI job "Script tests",
  which the required checks now include.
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
