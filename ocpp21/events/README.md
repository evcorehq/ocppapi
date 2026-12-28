# events

```go
import "github.com/evcorehq/ocppapi/ocpp21/events"
```

Package events is the Events API of OCPP 2.1. The CSMS calls
[EventsServiceClient.Subscribe] and gets what the Charging Stations reported, as
a stream of [Event] values, in the order the engine stored them.

Each event carries the request that the Charging Station sent, and the answer
the engine sent back where the answer says something:

```text
Connected, Disconnected          the WebSocket connection opened, closed
BootNotification                 use cases B01 to B03, with the answer
DataTransfer                     use case P02, with the answer
TransactionEvent                 functional block E, with the answer
FirmwareStatusNotification       use cases L01 and L02
LogStatusNotification            use case N01
MeterValues                      functional block J
NotifyCustomerInformation        use cases N09 and N10
NotifyDisplayMessages            use cases O03 and O04
NotifyEvent                      use cases N07 and N08
NotifyMonitoringReport           use case N02
NotifyReport                     use cases B07 and B08
ReservationStatusUpdate          functional block H
SecurityEventNotification        use case A04
StatusNotification               use case G01
BatterySwap                      use cases S01 to S03
ClearedChargingLimit             use case K13
ClosePeriodicEventStream         use case N13
NotifyChargingLimit              use cases K12 and K14
NotifyDERAlarm                   use case R05
NotifyDERStartStop               use case R04
NotifyEVChargingNeeds            use cases K15 and K17 to K19, with the answer
NotifyEVChargingSchedule         use cases K15 to K19, with the answer
NotifyPeriodicEventStream        use case N11, the data of a stream
NotifyPriorityCharging           use case K21
NotifySettlement                 use case C21, with the answer
OpenPeriodicEventStream          use case N11, with the answer
ReportChargingProfiles           use case K09
ReportDERControl                 use case R04
```

When the engine refuses a CALL, no event above tells of it. This one does, with
the payload as the Charging Station sent it:

```text
CallRefused                      the engine answered with a CALLERROR
```

NotifyPeriodicEventStream is a SEND message, so it has no answer (Part 4,
section 4.2.4).

The package reference also explains:

- [Delivery](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/events#hdr-Delivery)

## Example

Delivery is at least once. A CSMS keeps the id of each event it applied, skips
one it sees again, and passes the last id back in
SubscribeRequest.after_event_id when it subscribes again.

```go
package main

import (
    "fmt"

    "github.com/evcorehq/ocppapi/ocpp21/events"
    "github.com/evcorehq/ocppapi/ocpp21/messages"
    "github.com/evcorehq/ocppapi/ocpp21/types"
)

// The EVSE, connector and status of the example event.
const (
    evse      = 1
    connector = 1
    // The event arrives twice: delivery is at least once.
    deliveries = 2
    available  = types.
            ConnectorStatusEnumType_CONNECTOR_STATUS_ENUM_TYPE_AVAILABLE
)

// Delivery is at least once. A CSMS keeps the id of each event it applied,
// skips one it sees again, and passes the last id back in
// SubscribeRequest.after_event_id when it subscribes again.
func main() {
    event := &events.Event{
        EventId:    "e-1",
        StationId:  "CS001",
        ReceivedAt: nil,
        Body: &events.Event_StatusNotification{
            StatusNotification: &messages.StatusNotificationRequest{
                Timestamp:       nil,
                ConnectorStatus: available,
                EvseId:          evse,
                ConnectorId:     connector,
                CustomData:      nil,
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
        fmt.Println(event.GetStationId(), "EVSE", status.GetEvseId(),
            "connector", status.GetConnectorId(), status.GetConnectorStatus())
    }

    resume := &events.SubscribeRequest{AfterEventId: event.GetEventId()}
    fmt.Println("resume after", resume.GetAfterEventId())
}
```

Output:

```text
CS001 EVSE 1 connector 1 CONNECTOR_STATUS_ENUM_TYPE_AVAILABLE
skip e-1
resume after e-1
```

## Reference

| Name | What it is |
| --- | --- |
| [`RegisterEventsServiceHandler`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/events#RegisterEventsServiceHandler) | RegisterEventsServiceHandler registers the http handlers for service EventsService to "mux". |
| [`RegisterEventsServiceHandlerClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/events#RegisterEventsServiceHandlerClient) | RegisterEventsServiceHandlerClient registers the http handlers for service EventsService to "mux". |
| [`RegisterEventsServiceHandlerFromEndpoint`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/events#RegisterEventsServiceHandlerFromEndpoint) | RegisterEventsServiceHandlerFromEndpoint is same as RegisterEventsServiceHandler but automatically dials to "endpoint" and closes the connection when "ctx" gets done. |
| [`RegisterEventsServiceHandlerServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/events#RegisterEventsServiceHandlerServer) | RegisterEventsServiceHandlerServer registers the http handlers for service EventsService to "mux". |
| [`EventsServiceClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/events#EventsServiceClient) | EventsServiceClient is the client API for EventsService service. |
| [`EventsServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/events#EventsServiceServer) | EventsServiceServer is the server API for EventsService service. |
| [`UnsafeEventsServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/events#UnsafeEventsServiceServer) | UnsafeEventsServiceServer may be embedded to opt out of forward compatibility for this service. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/events).
This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Event]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/events#Event
[EventsServiceClient.Subscribe]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/events#EventsServiceClient.Subscribe
