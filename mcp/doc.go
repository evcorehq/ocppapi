// Package mcp holds the tool definitions of the engine for the Model Context
// Protocol (https://modelcontextprotocol.io), with which an AI agent operates
// the engine. Each operation of the Administration, Command and Data APIs is
// one tool.
//
// "make proto" generates tools.json from the protos, so the tools cannot
// differ from the gRPC API: the description of a tool is the comment of its
// RPC, and its input schema describes the request in the JSON of package
// [github.com/evcorehq/ocppapi/specjson]. The arguments of a tool call are
// therefore the JSON form of the request message, and the JSON form of the
// response message is the result.
//
// The name of a tool is the name of the operation, for example GetStation or
// RequestStartTransaction.
//
// This package defines the tools only. The engine serves them.
package mcp
