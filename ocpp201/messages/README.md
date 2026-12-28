# messages

```go
import "github.com/evcorehq/ocppapi/ocpp201/messages"
```

Package messages holds the messages of OCPP 2.0.1 that a Charging Station
starts, with their answers (Edition 4, Part 2, Messages), such as
[BootNotificationRequest] and [TransactionEventRequest]. The Data, Decider and
Events APIs share them.

The messages that the CSMS starts are in
[github.com/evcorehq/ocppapi/ocpp201/command], and the datatypes are in
[github.com/evcorehq/ocppapi/ocpp201/types].

The Go code in this package is generated from
proto/ocppapi/ocpp201/messages/v1/messages.proto. Do not edit the .pb.go file:
change the proto and run "make proto".

## Example

Read a BootNotificationRequest, as it comes over REST or in a stored event. The
Get methods are safe on a field that the Charging Station did not send.

```go
request := new(messages.BootNotificationRequest)

err := protojson.Unmarshal([]byte(`{
    "reason": "BOOT_REASON_ENUM_TYPE_POWER_UP",
    "chargingStation": {"vendorName": "Acme", "model": "One"}
}`), request)
if err != nil {
    fmt.Println(err)

    return
}

station := request.GetChargingStation()
fmt.Println(request.GetReason())
fmt.Println(station.GetVendorName(), station.GetModel())
fmt.Printf("%q\n", station.GetSerialNumber())
```

Output:

```text
BOOT_REASON_ENUM_TYPE_POWER_UP
Acme One
""
```

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/messages).
This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[BootNotificationRequest]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/messages#BootNotificationRequest
[TransactionEventRequest]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/messages#TransactionEventRequest
[github.com/evcorehq/ocppapi/ocpp201/command]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/command
[github.com/evcorehq/ocppapi/ocpp201/types]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/types
