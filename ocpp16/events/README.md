# events

```go
import "github.com/evcorehq/ocppapi/ocpp16/events"
```

Package events is the Events API of OCPP 1.6. The CSMS calls
[EventsServiceClient.Subscribe] and gets what the Charge Points reported, as a
stream of [Event] values, in the order the engine stored them.

Each event carries the fields of the .req message that the Charge Point sent, as
it sent them, and the answer the engine sent back where there is one:

```text
Connected                       the WebSocket connection opened
Disconnected                    the WebSocket connection closed
BootNotification                OCPP 1.6, section 4.2
StatusNotification              OCPP 1.6, section 4.9
StartTransaction                OCPP 1.6, section 4.8
MeterValues                     OCPP 1.6, section 4.7
StopTransaction                 OCPP 1.6, section 4.10
DataTransfer                    OCPP 1.6, section 4.3
DiagnosticsStatusNotification   OCPP 1.6, section 4.4
FirmwareStatusNotification      OCPP 1.6, section 4.5
```

The messages of the OCPP 1.6 Security Whitepaper:

```text
SecurityEventNotification          use case A04
LogStatusNotification              use case N01
SignedFirmwareStatusNotification   use case L01
```

When the engine refuses a CALL, no event above tells of it. This one does, with
the Payload as the Charge Point sent it:

```text
CallRefused   the engine answered with a CALLERROR
```

The package reference also explains:

- [Delivery](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/events#hdr-Delivery)

## Example

Delivery is at least once. A CSMS keeps the id of each event it applied, skips
one it sees again, and passes the last id back in
SubscribeRequest.after_event_id when it subscribes again.

```go
package main

import (
    "fmt"

    "github.com/evcorehq/ocppapi/ocpp16/events"
    "github.com/evcorehq/ocppapi/ocpp16/types"
)

// The connector, error code and status of the example event.
const (
    connector = 1
    // The event arrives twice: delivery is at least once.
    deliveries = 2
    noError    = types.ChargePointErrorCode_CHARGE_POINT_ERROR_CODE_NO_ERROR
    preparing  = types.ChargePointStatus_CHARGE_POINT_STATUS_PREPARING
)

// Delivery is at least once. A CSMS keeps the id of each event it applied,
// skips one it sees again, and passes the last id back in
// SubscribeRequest.after_event_id when it subscribes again.
func main() {
    event := &events.Event{
        EventId:    "e-1",
        StationId:  "CP001",
        ReceivedAt: nil,
        Body: &events.Event_StatusNotification{
            StatusNotification: &events.StatusNotification{
                ConnectorId:     connector,
                ErrorCode:       noError,
                Info:            nil,
                Status:          preparing,
                Timestamp:       nil,
                VendorId:        nil,
                VendorErrorCode: nil,
            },
        },
    }

    applied := map[string]bool{}

    for range deliveries {
        if applied[event.GetEventId()] {
            fmt.Println("skip", event.GetEventId())

            continue
        }

        applied[event.GetEventId()] = true

        status := event.GetStatusNotification()
        fmt.Println(event.GetStationId(), "connector",
            status.GetConnectorId(), status.GetStatus())
    }

    resume := &events.SubscribeRequest{AfterEventId: event.GetEventId()}
    fmt.Println("resume after", resume.GetAfterEventId())
}
```

Output:

```text
CP001 connector 1 CHARGE_POINT_STATUS_PREPARING
skip e-1
resume after e-1
```

## Reference

| Name | What it is |
| --- | --- |
| [`RegisterEventsServiceHandler`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/events#RegisterEventsServiceHandler) | RegisterEventsServiceHandler registers the http handlers for service EventsService to "mux". |
| [`RegisterEventsServiceHandlerClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/events#RegisterEventsServiceHandlerClient) | RegisterEventsServiceHandlerClient registers the http handlers for service EventsService to "mux". |
| [`RegisterEventsServiceHandlerFromEndpoint`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/events#RegisterEventsServiceHandlerFromEndpoint) | RegisterEventsServiceHandlerFromEndpoint is same as RegisterEventsServiceHandler but automatically dials to "endpoint" and closes the connection when "ctx" gets done. |
| [`RegisterEventsServiceHandlerServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/events#RegisterEventsServiceHandlerServer) | RegisterEventsServiceHandlerServer registers the http handlers for service EventsService to "mux". |
| [`EventsServiceClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/events#EventsServiceClient) | EventsServiceClient is the client API for EventsService service. |
| [`EventsServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/events#EventsServiceServer) | EventsServiceServer is the server API for EventsService service. |
| [`UnsafeEventsServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/events#UnsafeEventsServiceServer) | UnsafeEventsServiceServer may be embedded to opt out of forward compatibility for this service. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/events).
This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Event]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/events#Event
[EventsServiceClient.Subscribe]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/events#EventsServiceClient.Subscribe
