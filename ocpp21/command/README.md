# command

```go
import "github.com/evcorehq/ocppapi/ocpp21/command"
```

Package command is the Command API of OCPP 2.1. The CSMS calls the
[CommandServiceClient] to send a message that the CSMS starts (Edition 2, Part
2, Messages) to a Charging Station, and gets the Charging Station's answer back
as typed data.

There is one RPC per message, named as the spec names it (ADR 0015 in
evcorehq/ocpp):

```text
AFRRSignal                   Messages, section 1.2
AdjustPeriodicEventStream    Messages, section 1.1
CancelReservation            Messages, section 1.6
CertificateSigned            Messages, section 1.7
ChangeAvailability           Messages, section 1.8
ChangeTransactionTariff      Messages, section 1.9
ClearCache                   Messages, section 1.10
ClearChargingProfile         Messages, section 1.11
ClearDERControl              Messages, section 1.12
ClearDisplayMessage          Messages, section 1.13
ClearTariffs                 Messages, section 1.15
ClearVariableMonitoring      Messages, section 1.16
CostUpdated                  Messages, section 1.18
CustomerInformation          Messages, section 1.19
DataTransfer                 Messages, section 1.20
DeleteCertificate            Messages, section 1.21
GetBaseReport                Messages, section 1.24
GetChargingProfiles          Messages, section 1.27
GetCompositeSchedule         Messages, section 1.28
GetDERControl                Messages, section 1.29
GetDisplayMessages           Messages, section 1.30
GetInstalledCertificateIds   Messages, section 1.31
GetLocalListVersion          Messages, section 1.32
GetLog                       Messages, section 1.33
GetMonitoringReport          Messages, section 1.34
GetPeriodicEventStream       Messages, section 1.35
GetReport                    Messages, section 1.36
GetTariffs                   Messages, section 1.37
GetTransactionStatus         Messages, section 1.38
GetVariables                 Messages, section 1.39
InstallCertificate           Messages, section 1.41
NotifyAllowedEnergyTransfer  Messages, section 1.44
RequestBatterySwap           Messages, section 1.65
RequestStartTransaction      Messages, section 1.66
RequestStopTransaction       Messages, section 1.67
ReserveNow                   Messages, section 1.69
Reset                        Messages, section 1.70
SendLocalList                Messages, section 1.72
SetChargingProfile           Messages, section 1.73
SetDERControl                Messages, section 1.75
SetDefaultTariff             Messages, section 1.74
SetDisplayMessage            Messages, section 1.76
SetMonitoringBase            Messages, section 1.77
SetMonitoringLevel           Messages, section 1.78
SetNetworkProfile            Messages, section 1.79
SetVariableMonitoring        Messages, section 1.80
SetVariables                 Messages, section 1.81
TriggerMessage               Messages, section 1.85
UnlockConnector              Messages, section 1.86
UpdateDynamicSchedule        Messages, section 1.88
UpdateFirmware               Messages, section 1.89
UsePriorityCharging          Messages, section 1.90
```

Each request carries the station id and the fields of the request in the spec.
Each response carries the fields of the Charging Station's response. What the
Charging Station sends afterwards, for example the NotifyReportRequests after
GetBaseReport, comes through the Events API.

The package reference also explains:

- [Errors](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/command#hdr-Errors)

## Example

A CSMS asks Charging Station CS001 to start a transaction for idToken "04A2B3C4"
on EVSE 1. A gRPC client passes the message to
CommandServiceClient.RequestStartTransaction. In JSON, as over REST, it uses the
spec's field names.

```go
package main

import (
    "encoding/json"
    "fmt"

    "github.com/evcorehq/ocppapi/ocpp21/command"
    "github.com/evcorehq/ocppapi/ocpp21/types"
    "google.golang.org/protobuf/encoding/protojson"
    "google.golang.org/protobuf/proto"
)

// The EVSE to charge on, and the id that the CSMS gives to its request.
const (
    evse          = 1
    remoteStartID = 42
)

// A CSMS asks Charging Station CS001 to start a transaction for idToken
// "04A2B3C4" on EVSE 1. A gRPC client passes the message to
// CommandServiceClient.RequestStartTransaction. In JSON, as over REST, it uses
// the spec's field names.
func main() {
    request := &command.RequestStartTransactionRequest{
        StationId:    "CS001",
        EvseId:       proto.Int32(evse),
        GroupIdToken: nil,
        IdToken: &types.IdTokenType{
            AdditionalInfo: nil,
            IdToken:        "04A2B3C4",
            Type:           "ISO14443",
            CustomData:     nil,
        },
        RemoteStartId:   remoteStartID,
        ChargingProfile: nil,
        CustomData:      nil,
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

    out, err := json.MarshalIndent(fields, "", "  ")
    if err != nil {
        fmt.Println(err)

        return
    }

    fmt.Println(string(out))
}
```

Output:

```text
{
  "evseId": 1,
  "idToken": {
    "idToken": "04A2B3C4",
    "type": "ISO14443"
  },
  "remoteStartId": 42,
  "stationId": "CS001"
}
```

## Reference

| Name | What it is |
| --- | --- |
| [`RegisterCommandServiceHandler`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/command#RegisterCommandServiceHandler) | RegisterCommandServiceHandler registers the http handlers for service CommandService to "mux". |
| [`RegisterCommandServiceHandlerClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/command#RegisterCommandServiceHandlerClient) | RegisterCommandServiceHandlerClient registers the http handlers for service CommandService to "mux". |
| [`RegisterCommandServiceHandlerFromEndpoint`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/command#RegisterCommandServiceHandlerFromEndpoint) | RegisterCommandServiceHandlerFromEndpoint is same as RegisterCommandServiceHandler but automatically dials to "endpoint" and closes the connection when "ctx" gets done. |
| [`RegisterCommandServiceHandlerServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/command#RegisterCommandServiceHandlerServer) | RegisterCommandServiceHandlerServer registers the http handlers for service CommandService to "mux". |
| [`CommandServiceClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/command#CommandServiceClient) | CommandServiceClient is the client API for CommandService service. |
| [`CommandServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/command#CommandServiceServer) | CommandServiceServer is the server API for CommandService service. |
| [`UnsafeCommandServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/command#UnsafeCommandServiceServer) | UnsafeCommandServiceServer may be embedded to opt out of forward compatibility for this service. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/command).
This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[CommandServiceClient]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/command#CommandServiceClient
