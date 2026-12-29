# events

```go
import "github.com/evcorehq/ocppapi/ocpp201/events"
```

Package events holds what a Charging Station of OCPP 2.0.1 reports. The Events
API, [github.com/evcorehq/ocppapi/events], streams each [Event] with its id and
its station.

Each event carries the request that the Charging Station sent, and the answer
the engine sent back where the answer says something:

```text
Connected, Disconnected            the WebSocket connection opened, closed
BootNotification                   use cases B01 to B03, with the answer
DataTransfer                       use case P02, with the answer
TransactionEvent                   functional block E, with the answer
FirmwareStatusNotification         use cases L01 and L02
LogStatusNotification              use case N01
MeterValues                        functional block J
NotifyCustomerInformation          use cases N09 and N10
NotifyDisplayMessages              use cases O03 and O04
NotifyEvent                        use cases N07 and N08
NotifyMonitoringReport             use case N02
NotifyReport                       use cases B07 and B08
PublishFirmwareStatusNotification  use case L03
ReservationStatusUpdate            functional block H
SecurityEventNotification          use case A04
StatusNotification                 use case G01
ClearedChargingLimit               use case K13
NotifyChargingLimit                use cases K12 and K14
ReportChargingProfiles             use case K09
NotifyEVChargingNeeds              use cases K15 and K17, with the answer
NotifyEVChargingSchedule           use cases K15 to K17, with the answer
```

One more event tells of a CALL that broke a rule of the spec, or whose Action
the engine does not handle, with the payload as the Charging Station sent it:

```text
CallRefused                        the engine answered with a CALLERROR
```

This package holds the generated code only. The Go code is generated from
proto/ocppapi/ocpp201/events/v1/events.proto. Do not edit the .pb.go files:
change the proto and run "make proto".

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/events).
This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Event]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/events#Event
[github.com/evcorehq/ocppapi/events]: https://pkg.go.dev/github.com/evcorehq/ocppapi/events
