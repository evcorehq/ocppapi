// Package command is the Command API. The CSMS calls it to send a message to a
// charging station of any OCPP version, and gets the station's answer back.
//
// [CommandServiceClient] has one method per message that the CSMS starts. Its
// name and its fields are those of OCPP 2.1 (Part 2, Messages). The caller
// does not say which version the station speaks: the engine knows it from the
// WebSocket connection, and writes the message in that version. Three messages
// exist in OCPP 1.6 only: ChangeConfiguration, GetConfiguration and
// GetDiagnostics.
//
// # The spec decides
//
//   - One request is one message to the station.
//   - A field or a value that the version of the station cannot express is
//     refused, and the error names it. The station gets nothing.
//   - The engine checks the lengths of the version of the station. The comments
//     give those of OCPP 2.1.
//   - The response holds only what the station said.
//   - [Exchange], in every response, shows the CALL and the CALLRESULT, and the
//     required fields that the version has no place for. The JSON values are
//     the ones on the wire. The order of the fields and the digits of a number
//     can differ.
//
// Package [github.com/evcorehq/ocppapi/translate] has the rules. The comment
// of each method lists the versions that have the message.
//
// # Errors
//
// The code of the gRPC status tells what happened:
//
//	INVALID_ARGUMENT      a field or a value breaks the spec of the version
//	FAILED_PRECONDITION   the version does not have the message, or the
//	                      registration status of the station does not allow it
//	UNAVAILABLE           the station is not connected, or its connection
//	                      closed before the message went out; or an earlier
//	                      command took the whole time; or the client lost the
//	                      connection to the engine
//	DEADLINE_EXCEEDED     the station sent no answer in time, or its
//	                      connection closed first
//	ABORTED               the station answered with a CALLERROR; the status
//	                      carries a [CallError]
//	INTERNAL              the answer of the station breaks the spec, or the
//	                      engine failed
//
// With DEADLINE_EXCEEDED and INTERNAL the command may have run on the station.
// With ABORTED the station got it. In the other cases nothing was sent, except
// when the client lost the connection to the engine: gRPC gives UNAVAILABLE for
// that too, and the command may have run.
//
// # Times
//
// RFC 3339 allows the year 0000, and a station without a clock can send it. A
// google.protobuf.Timestamp starts at 0001-01-01T00:00:00Z, so an earlier time
// is that one here.
//
// A time of the caller has at most 3 decimals for the seconds in OCPP 2.0.1 and
// 2.1 (Part 2, section 2.1.4). The engine refuses more with INVALID_ARGUMENT.
//
// The engine serves this API; this package holds the generated code only.
// The Go code is generated from proto/ocppapi/command/v1/command.proto. Do not
// edit the .pb.go files: change the proto and run "make proto".
package command
