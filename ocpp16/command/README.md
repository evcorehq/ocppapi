# command

```go
import "github.com/evcorehq/ocppapi/ocpp16/command"
```

Package command is the Command API of OCPP 1.6. The CSMS calls the
[CommandServiceClient] to send an operation that the Central System initiates
(OCPP 1.6, chapter 5) to a Charge Point, and gets the Charge Point's answer back
as typed data.

There is one RPC per operation, named as the spec names it (decision D4, ADR
0015 in evcorehq/ocpp):

```text
CancelReservation        OCPP 1.6, section 5.1
ChangeAvailability       OCPP 1.6, section 5.2
ChangeConfiguration      OCPP 1.6, section 5.3
ClearCache               OCPP 1.6, section 5.4
ClearChargingProfile     OCPP 1.6, section 5.5
DataTransfer             OCPP 1.6, section 5.6
GetCompositeSchedule     OCPP 1.6, section 5.7
GetConfiguration         OCPP 1.6, section 5.8
GetDiagnostics           OCPP 1.6, section 5.9
GetLocalListVersion      OCPP 1.6, section 5.10
RemoteStartTransaction   OCPP 1.6, section 5.11
RemoteStopTransaction    OCPP 1.6, section 5.12
ReserveNow               OCPP 1.6, section 5.13
Reset                    OCPP 1.6, section 5.14
SendLocalList            OCPP 1.6, section 5.15
SetChargingProfile       OCPP 1.6, section 5.16
TriggerMessage           OCPP 1.6, section 5.17
UnlockConnector          OCPP 1.6, section 5.18
UpdateFirmware           OCPP 1.6, section 5.19
```

The operations of the OCPP 1.6 Security Whitepaper:

```text
CertificateSigned            use cases A02 and A03
DeleteCertificate            use case M04
ExtendedTriggerMessage       section 5.5
GetInstalledCertificateIds   use case M03
GetLog                       use case N01
InstallCertificate           use case M05
SignedUpdateFirmware         use case L01
```

Each request carries the station id and the fields of the .req message. Each
response carries the fields of the .conf message.

The package reference also explains:

- [Errors](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/command#hdr-Errors)
- [REST](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/command#hdr-REST)

## Example

A CSMS asks Charge Point CP001 to start a transaction for idTag "04A2B3C4" on
connector 1 (OCPP 1.6, section 5.11). A gRPC client passes the message to
CommandServiceClient.RemoteStartTransaction. In JSON, as over REST, it uses the
spec's field names.

```go
package main

import (
    "encoding/json"
    "fmt"

    "github.com/evcorehq/ocppapi/ocpp16/command"
    "google.golang.org/protobuf/encoding/protojson"
    "google.golang.org/protobuf/proto"
)

// connector is the connector to start the transaction on.
const connector = 1

// A CSMS asks Charge Point CP001 to start a transaction for idTag
// "04A2B3C4" on connector 1 (OCPP 1.6, section 5.11). A gRPC client passes
// the message to CommandServiceClient.RemoteStartTransaction. In JSON, as
// over REST, it uses the spec's field names.
func main() {
    request := &command.RemoteStartTransactionRequest{
        StationId:       "CP001",
        ConnectorId:     proto.Int32(connector),
        IdTag:           "04A2B3C4",
        ChargingProfile: nil,
    }

    data, err := protojson.Marshal(request)
    if err != nil {
        fmt.Println(err)

        return
    }

    // protojson does not promise stable spacing, so print the fields
    // through encoding/json, which sorts them.
    var fields map[string]any

    err = json.Unmarshal(data, &fields)
    if err != nil {
        fmt.Println(err)

        return
    }

    out, err := json.Marshal(fields)
    if err != nil {
        fmt.Println(err)

        return
    }

    fmt.Println(string(out))
}
```

Output:

```text
{"connectorId":1,"idTag":"04A2B3C4","stationId":"CP001"}
```

## Reference

| Name | What it is |
| --- | --- |
| [`RegisterCommandServiceHandler`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/command#RegisterCommandServiceHandler) | RegisterCommandServiceHandler registers the http handlers for service CommandService to "mux". |
| [`RegisterCommandServiceHandlerClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/command#RegisterCommandServiceHandlerClient) | RegisterCommandServiceHandlerClient registers the http handlers for service CommandService to "mux". |
| [`RegisterCommandServiceHandlerFromEndpoint`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/command#RegisterCommandServiceHandlerFromEndpoint) | RegisterCommandServiceHandlerFromEndpoint is same as RegisterCommandServiceHandler but automatically dials to "endpoint" and closes the connection when "ctx" gets done. |
| [`RegisterCommandServiceHandlerServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/command#RegisterCommandServiceHandlerServer) | RegisterCommandServiceHandlerServer registers the http handlers for service CommandService to "mux". |
| [`CommandServiceClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/command#CommandServiceClient) | CommandServiceClient is the client API for CommandService service. |
| [`CommandServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/command#CommandServiceServer) | CommandServiceServer is the server API for CommandService service. |
| [`UnsafeCommandServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/command#UnsafeCommandServiceServer) | UnsafeCommandServiceServer may be embedded to opt out of forward compatibility for this service. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/command).
This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[CommandServiceClient]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/command#CommandServiceClient
