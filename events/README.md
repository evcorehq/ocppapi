# events

```go
import "github.com/evcorehq/ocppapi/events"
```

Package events is the Events API. The CSMS calls [EventsServiceClient.Subscribe]
and gets what the charging stations of every OCPP version reported, as a stream
of [Event] values, in the order the engine stored them.

The engine does not translate a report. The body of an event has the names and
the fields of the OCPP version that the station speaks:

```text
[github.com/evcorehq/ocppapi/ocpp16/events]    OCPP 1.6
[github.com/evcorehq/ocppapi/ocpp201/events]   OCPP 2.0.1
[github.com/evcorehq/ocppapi/ocpp21/events]    OCPP 2.1
```

The package reference also explains:

- [Delivery](https://pkg.go.dev/github.com/evcorehq/ocppapi/events#hdr-Delivery)
- [Times](https://pkg.go.dev/github.com/evcorehq/ocppapi/events#hdr-Times)

## Example

Delivery is at least once. A CSMS keeps the id of each event it applied, skips
one it sees again, and passes the last id back in
SubscribeRequest.after_event_id when it subscribes again.

```go
event := new(events.Event)
event.EventId = "e-1"
event.StationId = "CS001"
event.Body = &events.Event_Ocpp21{Ocpp21: new(events21.Event)}

applied := map[string]bool{}

// The event arrives twice.
for _, received := range []*events.Event{event, event} {
    if applied[received.GetEventId()] {
        fmt.Println("skip", received.GetEventId())

        continue
    }

    applied[received.GetEventId()] = true

    fmt.Println("apply", received.GetEventId())
}

resume := &events.SubscribeRequest{AfterEventId: event.GetEventId()}
fmt.Println("resume after", resume.GetAfterEventId())
```

Output:

```text
apply e-1
skip e-1
resume after e-1
```

## Reference

| Name | What it is |
| --- | --- |
| [`RegisterEventsServiceHandler`](https://pkg.go.dev/github.com/evcorehq/ocppapi/events#RegisterEventsServiceHandler) | RegisterEventsServiceHandler registers the http handlers for service EventsService to "mux". |
| [`RegisterEventsServiceHandlerClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/events#RegisterEventsServiceHandlerClient) | RegisterEventsServiceHandlerClient registers the http handlers for service EventsService to "mux". |
| [`RegisterEventsServiceHandlerFromEndpoint`](https://pkg.go.dev/github.com/evcorehq/ocppapi/events#RegisterEventsServiceHandlerFromEndpoint) | RegisterEventsServiceHandlerFromEndpoint is same as RegisterEventsServiceHandler but automatically dials to "endpoint" and closes the connection when "ctx" gets done. |
| [`RegisterEventsServiceHandlerServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/events#RegisterEventsServiceHandlerServer) | RegisterEventsServiceHandlerServer registers the http handlers for service EventsService to "mux". |
| [`EventsServiceClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/events#EventsServiceClient) | EventsServiceClient is the client API for EventsService service. |
| [`EventsServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/events#EventsServiceServer) | EventsServiceServer is the server API for EventsService service. |
| [`UnsafeEventsServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/events#UnsafeEventsServiceServer) | UnsafeEventsServiceServer may be embedded to opt out of forward compatibility for this service. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/events).
This package is part of [`ocppapi`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Event]: https://pkg.go.dev/github.com/evcorehq/ocppapi/events#Event
[EventsServiceClient.Subscribe]: https://pkg.go.dev/github.com/evcorehq/ocppapi/events#EventsServiceClient.Subscribe
