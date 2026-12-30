# command

```go
import "github.com/evcorehq/ocppapi/command"
```

Package command is the Command API. The CSMS calls it to send a message to a
charging station of any OCPP version, and gets the station's answer back.

[CommandServiceClient] has one method per message that the CSMS starts. Its name
and its fields are those of OCPP 2.1 (Part 2, Messages). The caller does not say
which version the station speaks: the engine knows it from the WebSocket
connection, and writes the message in that version. Three messages exist in OCPP
1.6 only: ChangeConfiguration, GetConfiguration and GetDiagnostics.

The package reference also explains:

- [The spec decides](https://pkg.go.dev/github.com/evcorehq/ocppapi/command#hdr-The_spec_decides)
- [Errors](https://pkg.go.dev/github.com/evcorehq/ocppapi/command#hdr-Errors)
- [Times](https://pkg.go.dev/github.com/evcorehq/ocppapi/command#hdr-Times)

## Example

Start a transaction. The request is the same for each OCPP version, and the
response shows the messages as they went over the wire. This station speaks OCPP
1.6, so it got a RemoteStartTransaction.

```go
package main

import (
    "context"
    "fmt"

    "github.com/evcorehq/ocppapi/command"
    "github.com/evcorehq/ocppapi/ocpp21/types"
    "google.golang.org/grpc"
)

const (
    evse          = 1
    remoteStartID = 42
)

// engine stands in for the client of a real engine, which
// command.NewCommandServiceClient returns. Its station speaks OCPP 1.6.
type engine struct {
    command.CommandServiceClient
}

// RequestStartTransaction returns the answer of the station.
func (engine) RequestStartTransaction(
    context.Context, *command.RequestStartTransactionRequest,
    ...grpc.CallOption,
) (*command.RequestStartTransactionResponse, error) {
    response := new(command.RequestStartTransactionResponse)
    response.Status = types.

        RequestStartStopStatusEnumType_REQUEST_START_STOP_STATUS_ENUM_TYPE_ACCEPTED
    response.Exchange = &command.Exchange{
        OcppVersion: "1.6",
        Action:      "RemoteStartTransaction",
        Request:     `{"connectorId":1,"idTag":"04E91C5A"}`,
        Response:    `{"status":"Accepted"}`,
        Omitted:     []string{"idToken.type", "remoteStartId"},
    }

    return response, nil
}

// Start a transaction. The request is the same for each OCPP version, and the
// response shows the messages as they went over the wire. This station speaks
// OCPP 1.6, so it got a RemoteStartTransaction.
func main() {
    var client command.CommandServiceClient = engine{CommandServiceClient: nil}

    request := new(command.RequestStartTransactionRequest)
    request.StationId = "CP001"
    request.EvseId = new(int32(evse))
    request.RemoteStartId = remoteStartID
    request.IdToken = new(types.IdTokenType)
    request.IdToken.IdToken = "04E91C5A"
    request.IdToken.Type = "ISO14443"

    response, err := client.RequestStartTransaction(
        context.Background(), request,
    )
    if err != nil {
        fmt.Println(err)

        return
    }

    exchange := response.GetExchange()
    fmt.Println("OCPP", exchange.GetOcppVersion(), exchange.GetAction())
    fmt.Println("sent", exchange.GetRequest())
    fmt.Println("got", exchange.GetResponse())
    fmt.Println("not sent", exchange.GetOmitted())
}
```

Output:

```text
OCPP 1.6 RemoteStartTransaction
sent {"connectorId":1,"idTag":"04E91C5A"}
got {"status":"Accepted"}
not sent [idToken.type remoteStartId]
```

## Reference

| Name | What it is |
| --- | --- |
| [`RegisterCommandServiceHandler`](https://pkg.go.dev/github.com/evcorehq/ocppapi/command#RegisterCommandServiceHandler) | RegisterCommandServiceHandler registers the http handlers for service CommandService to "mux". |
| [`RegisterCommandServiceHandlerClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/command#RegisterCommandServiceHandlerClient) | RegisterCommandServiceHandlerClient registers the http handlers for service CommandService to "mux". |
| [`RegisterCommandServiceHandlerFromEndpoint`](https://pkg.go.dev/github.com/evcorehq/ocppapi/command#RegisterCommandServiceHandlerFromEndpoint) | RegisterCommandServiceHandlerFromEndpoint is same as RegisterCommandServiceHandler but automatically dials to "endpoint" and closes the connection when "ctx" gets done. |
| [`RegisterCommandServiceHandlerServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/command#RegisterCommandServiceHandlerServer) | RegisterCommandServiceHandlerServer registers the http handlers for service CommandService to "mux". |
| [`CommandServiceClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/command#CommandServiceClient) | CommandServiceClient is the client API for CommandService service. |
| [`CommandServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/command#CommandServiceServer) | CommandServiceServer is the server API for CommandService service. |
| [`UnsafeCommandServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/command#UnsafeCommandServiceServer) | UnsafeCommandServiceServer may be embedded to opt out of forward compatibility for this service. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/command).
This package is part of [`ocppapi`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[CommandServiceClient]: https://pkg.go.dev/github.com/evcorehq/ocppapi/command#CommandServiceClient
