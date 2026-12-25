// Package mcp holds the tool definitions of the engine for the Model Context
// Protocol (https://modelcontextprotocol.io), with which an AI agent operates
// the engine. Each operation of the Administration API and of the Command and
// Data APIs of each OCPP version is one tool.
//
// "make proto" generates tools.json from the protos, so the tools cannot
// differ from the gRPC API: the description of a tool is the comment of its
// RPC, and its input schema describes the request in the JSON mapping of
// protobuf (https://protobuf.dev/programming-guides/json/). The arguments of
// a tool call are therefore the JSON form of the request message, and the
// JSON form of the response message is the result.
//
// The name of a tool is the name of the operation, for example GetStation. An
// operation of an OCPP version has that version before it, for example
// ocpp16_RemoteStartTransaction.
//
// This package defines the tools only. The engine serves them.
package mcp
