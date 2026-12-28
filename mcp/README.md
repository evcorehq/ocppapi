# mcp

```go
import "github.com/evcorehq/ocppapi/mcp"
```

Package mcp holds the tool definitions of the engine for the Model Context
Protocol (<https://modelcontextprotocol.io>), with which an AI agent operates
the engine. Each operation of the Administration API and of the Command and Data
APIs of each OCPP version is one tool.

"make proto" generates tools.json from the protos, so the tools cannot differ
from the gRPC API: the description of a tool is the comment of its RPC, and its
input schema describes the request in the JSON mapping of protobuf
(<https://protobuf.dev/programming-guides/json/>). The arguments of a tool call
are therefore the JSON form of the request message, and the JSON form of the
response message is the result.

The name of a tool is the name of the operation, for example GetStation. An
operation of an OCPP version has that version before it, for example
ocpp16_RemoteStartTransaction.

This package defines the tools only. The engine serves them.

## Example

A server offers each tool to the agent and calls its gRPC method.

```go
for _, tool := range mcp.Tools() {
    if tool.Name == "ocpp16_Reset" {
        fmt.Println(tool.Description)
        fmt.Println(tool.Method)
    }
}
```

Output:

```text
Reset asks the Charge Point to reset itself (OCPP 1.6, section 5.14).
/ocppapi.ocpp16.command.v1.CommandService/Reset
```

## Reference

| Name | What it is |
| --- | --- |
| [`Tool`](https://pkg.go.dev/github.com/evcorehq/ocppapi/mcp#Tool) | Tool is the definition of one tool. |
| [`Tools`](https://pkg.go.dev/github.com/evcorehq/ocppapi/mcp#Tools) | Tools returns the definition of every tool, ordered by proto file and then as the proto gives them. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/mcp).
This package is part of [`ocppapi`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
