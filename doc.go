// Package ocppapi holds the API contracts of the evcore OCPP engine: the
// protos and the Go code generated from them.
//
// The engine is a pure OCPP engine for the CSMS side. It is not a CSMS. A
// CSMS, a gateway or any other program talks to the engine through these
// contracts, and needs nothing else from it.
//
// Each contract is its own package: the gateway contract, which joins the
// OCPP-J gateway to the core; the Administration API; and the Command,
// Events, Data and Decider APIs of each OCPP version. Package openapi holds
// the OpenAPI document of the same APIs over REST. This root package holds no
// code.
//
// The protos live under proto/ in the repository. The Go code is generated
// with buf and committed, so a consumer needs no code generator.
package ocppapi
