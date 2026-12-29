# translate

```go
import "github.com/evcorehq/ocppapi/translate"
```

Package translate puts a request of the Command API in the form of the OCPP
version that a station speaks, and the answer of the station in the form of the
API.

A request of the API has the names and the fields of OCPP 2.1. The caller does
not know the version of the station: the engine does, from the WebSocket
connection. [New] gives the one CALL to send, and [Call.Response] reads its
answer.

The spec decides each rule:

- A station of OCPP 2.1 or 2.0.1 gets the fields of the request as they are,
  without the station id. OCPP 2.1 only adds messages, fields and values to OCPP
  2.0.1, so New refuses the ones that the official schema of the version does
  not have.
- A station of OCPP 1.6 gets the message that has the same purpose. The code
  cites the section of OCPP 1.6 or of its Security Whitepaper for each message,
  field and value.
- New refuses what the version cannot express, and names the field in a
  [FieldError]. A message that the version does not have is [ErrAction].
- Four fields that OCPP 2.1 requires have no place in OCPP 1.6. New does not
  send them, and lists them in [Call].Omitted.
- Response adds no status. It changes two values of OCPP 1.6 to the form of OCPP
  2.1: a listVersion of -1 is the versionNumber 0 (D02.FR.03), and each
  installed certificate has the certificateType that the request asked for.

One rule is not of the spec: the reset type Immediate is another name of Soft in
OCPP 1.6.

The package works on the names and the values, not on the rules inside one
version, such as the length of a text. The engine checks the payload with the
message library of the version before it sends it.

## Example

One request gives the message of the version that the station speaks.

```go
const evse, remoteStartID = 1, 42

request := new(command.RequestStartTransactionRequest)
request.StationId = "CP001"
request.EvseId = new(int32(evse))
request.RemoteStartId = remoteStartID
request.IdToken = new(types.IdTokenType)
request.IdToken.IdToken = "04E91C5A"
request.IdToken.Type = "ISO14443"

for _, version := range []translate.Version{
    translate.OCPP16, translate.OCPP21,
} {
    call, err := translate.New(version, request)
    if err != nil {
        fmt.Println(err)

        return
    }

    fmt.Println("OCPP", version, call.Action)
    fmt.Println(string(call.Payload), call.Omitted)
}
```

Output:

```text
OCPP 1.6 RemoteStartTransaction
{"connectorId":1,"idTag":"04E91C5A"} [idToken.type remoteStartId]
OCPP 2.1 RequestStartTransaction
{"evseId":1,"idToken":{"idToken":"04E91C5A","type":"ISO14443"},"remoteStartId":42} []
```

## Reference

| Name | What it is |
| --- | --- |
| [`Call`](https://pkg.go.dev/github.com/evcorehq/ocppapi/translate#Call) | Call is what the engine sends to a station for one request of the API. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocppapi/translate#New) | New returns the CALL for a station that speaks version. |
| [`FieldError`](https://pkg.go.dev/github.com/evcorehq/ocppapi/translate#FieldError) | FieldError reports a field or a value that the OCPP version cannot express, or a required field that is not there. |
| [`Version`](https://pkg.go.dev/github.com/evcorehq/ocppapi/translate#Version) | Version is an OCPP version, as the spec writes it. |
| [`OCPP16`](https://pkg.go.dev/github.com/evcorehq/ocppapi/translate#OCPP16) | The versions that a station can speak. |
| [`OCPP201`](https://pkg.go.dev/github.com/evcorehq/ocppapi/translate#OCPP201) | The versions that a station can speak. |
| [`OCPP21`](https://pkg.go.dev/github.com/evcorehq/ocppapi/translate#OCPP21) | The versions that a station can speak. |
| [`ErrAction`](https://pkg.go.dev/github.com/evcorehq/ocppapi/translate#ErrAction) | ErrAction reports a request that the OCPP version does not have. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/translate).
This package is part of [`ocppapi`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Call.Response]: https://pkg.go.dev/github.com/evcorehq/ocppapi/translate#Call.Response
[Call]: https://pkg.go.dev/github.com/evcorehq/ocppapi/translate#Call
[ErrAction]: https://pkg.go.dev/github.com/evcorehq/ocppapi/translate#ErrAction
[FieldError]: https://pkg.go.dev/github.com/evcorehq/ocppapi/translate#FieldError
[New]: https://pkg.go.dev/github.com/evcorehq/ocppapi/translate#New
