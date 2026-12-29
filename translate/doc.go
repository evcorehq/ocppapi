// Package translate puts a request of the Command API in the form of the OCPP
// version that a station speaks, and the answer of the station in the form of
// the API.
//
// A request of the API has the names and the fields of OCPP 2.1. The caller
// does not know the version of the station: the engine does, from the
// WebSocket connection. [New] gives the one CALL to send, and [Call.Response]
// reads its answer.
//
// The spec decides each rule:
//
//   - A station of OCPP 2.1 or 2.0.1 gets the fields of the request as they
//     are, without the station id. OCPP 2.1 only adds messages, fields and
//     values to OCPP 2.0.1, so New refuses the ones that the official schema of
//     the version does not have.
//   - A station of OCPP 1.6 gets the message that has the same purpose. The
//     code cites the section of OCPP 1.6 or of its Security Whitepaper for
//     each message, field and value.
//   - New refuses what the version cannot express, and names the field in a
//     [FieldError]. A message that the version does not have is [ErrAction].
//   - Four fields that OCPP 2.1 requires have no place in OCPP 1.6. New does
//     not send them, and lists them in [Call].Omitted.
//   - Response adds no status. It changes two values of OCPP 1.6 to the form of
//     OCPP 2.1: a listVersion of -1 is the versionNumber 0 (D02.FR.03), and
//     each installed certificate has the certificateType that the request asked
//     for.
//
// One rule is not of the spec: the reset type Immediate is another name of
// Soft in OCPP 1.6.
//
// The package works on the names and the values, not on the rules inside one
// version, such as the length of a text. The engine checks the payload with
// the message library of the version before it sends it.
package translate
