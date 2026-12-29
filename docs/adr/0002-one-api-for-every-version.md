# 0002. One Command, Events and Data API for every OCPP version

- Status: Accepted
- Date: 2026-12-29
- Replaces: ADR 0015 of `evcorehq/ocpp`, for the Command, Events and Data APIs

## Context

Each OCPP version had its own Command, Events and Data API. 116 commands had
only 59 different names, and a CSMS wrote the same command three times. The
caller also had to know the version of the station, which the engine already
knows from the subprotocol of the WebSocket connection (OCPP-J, section 3.1.2).

OCPP 2.1 only adds to the commands of OCPP 2.0.1: the JSON schemas show two
fields that became optional, and no field that left. OCPP 1.6 differs more, but
most of its messages have a message of the same purpose in OCPP 2.1.

## Decision

- **One API, in the form of OCPP 2.1.** One RPC and one REST operation per
  message. Three messages of OCPP 1.6 without an equal keep their own:
  ChangeConfiguration, GetConfiguration and GetDiagnostics.
- **The caller never gives the version.** The engine takes it from the
  connection.
- **The translation is in this module**, in package `translate`, next to the
  API that it reads. It works on JSON, so the module still imports no other
  evcorehq module. The engine checks the result with the message library of the
  version.
- **The spec decides.** Each rule cites the text of the spec. A message, a field
  or a value that a version cannot express is refused, and the error names it.
  One request is one message. The response holds no status that the station did
  not send.
- **Four required fields are left out for OCPP 1.6**, because no field of 1.6
  holds them: `remoteStartId`, the `id` of a charging schedule, the `type` of an
  idToken and the `requestId` of an UpdateFirmware without a signature. The
  response lists them in `exchange.omitted`.
- **`Immediate` is another name of `Soft` in OCPP 1.6.** Both stop the
  transactions and then restart the station. This name is ours, not the spec's.
  `OnIdle` is refused, because OCPP 1.6 cannot wait for the end of a
  transaction.
- **Two names for one trigger.** `FirmwareStatusNotification` in
  ExtendedTriggerMessage asks for a SignedFirmwareStatusNotification (Security
  Whitepaper, section 6.16), and in TriggerMessage for another message. So the
  API calls the first one `SignedFirmwareStatusNotification`, for OCPP 1.6 only.
- **Reports are not translated.** The CSMS gets an event, the state and a
  transaction in the form of the version of the station. A translation would
  lose or invent facts.
- **The Decider stays per version**, because its answers become messages of
  that version.
- **REST and MCP use the JSON of the spec**, through package `specjson`: `OnIdle`
  and not `RESET_ENUM_TYPE_ON_IDLE`.

## Consequences

- A CSMS writes each command once. The response still teaches what each version
  sends, because `exchange` shows both messages as they went over the wire.
- A CSMS that sends a field that only OCPP 2.1 has gets an error from an older
  station. It must handle that error, or not send the field.
- The change breaks every client of the earlier versions of the module.
- Stored events stay readable: the shared event keeps the numbers of the fields
  that moved to it.
