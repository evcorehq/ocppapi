# events

```go
import "github.com/evcorehq/ocppapi/ocpp16/events"
```

Package events holds what a Charge Point of OCPP 1.6 reports. The Events API,
[github.com/evcorehq/ocppapi/events], streams each [Event] with its id and its
station.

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

One more event tells of a CALL that broke a rule of the spec, or whose Action
the engine does not handle, with the Payload as the Charge Point sent it:

```text
CallRefused   the engine answered with a CALLERROR
```

This package holds the generated code only. The Go code is generated from
proto/ocppapi/ocpp16/events/v1/events.proto. Do not edit the .pb.go files:
change the proto and run "make proto".

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/events).
This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Event]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/events#Event
[github.com/evcorehq/ocppapi/events]: https://pkg.go.dev/github.com/evcorehq/ocppapi/events
