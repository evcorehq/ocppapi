// Package ocppapi holds the API contracts of the evcore OCPP engine: the
// protos and the Go code generated from them.
//
// The engine is a pure OCPP engine for the CSMS side. It is not a CSMS. A
// CSMS, a gateway or any other program talks to the engine through these
// contracts, and needs nothing else from it.
//
// # The packages
//
// Each contract is its own package:
//
//   - [github.com/evcorehq/ocppapi/admin] is the Administration API: the
//     stations that may connect, and the operators.
//   - [github.com/evcorehq/ocppapi/command],
//     [github.com/evcorehq/ocppapi/events] and
//     [github.com/evcorehq/ocppapi/data] are the Command, Events and Data
//     APIs. Each serves the stations of every OCPP version.
//   - [github.com/evcorehq/ocppapi/ocpp16],
//     [github.com/evcorehq/ocppapi/ocpp201] and
//     [github.com/evcorehq/ocppapi/ocpp21] group what belongs to one OCPP
//     version: the Decider API, and the events and the stored data of its
//     stations.
//   - [github.com/evcorehq/ocppapi/translate] turns a request of the Command
//     API into the message of the version of the station.
//   - [github.com/evcorehq/ocppapi/specjson] reads and writes a message as JSON
//     in the form of the spec.
//   - [github.com/evcorehq/ocppapi/gateway] is the gateway contract, which
//     joins the OCPP-J gateway to the core.
//   - [github.com/evcorehq/ocppapi/openapi] holds the OpenAPI document of the
//     same APIs over REST.
//   - [github.com/evcorehq/ocppapi/mcp] holds the same operations as tools for
//     an AI agent.
//
// This root package holds no code.
//
// # Which API to use
//
//   - To send a message to a station, call the Command API.
//   - To learn what a station reports, subscribe to the Events API.
//   - To read what the engine stored, call the Data API.
//   - To answer a business question, such as whether an idToken may charge,
//     serve the Decider API. The engine calls it.
//
// # The protos
//
// The protos live under proto/ in the repository. The Go code is generated
// with buf and committed, so a consumer needs no code generator.
package ocppapi
