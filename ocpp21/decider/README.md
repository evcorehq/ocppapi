# decider

```go
import "github.com/evcorehq/ocppapi/ocpp21/decider"
```

Package decider is the Decider API of OCPP 2.1. The CSMS implements the
[DeciderServiceServer], and the engine calls it for the business answers of the
CSMS (ADR 0016 in evcorehq/ocpp):

```text
Authorize          may this idToken charge (functional block C)
BootNotification   is the Charging Station accepted (use cases B01 to B03)
DataTransfer       the answer to vendor data (use case P02)
SignCertificate    can the CSMS get this certificate signed (A02 and A03)
TransactionEvent   the status of the idToken, and the cost (block E)

Get15118EVCertificate      a contract certificate for an EV (M01 and M02)
GetCertificateChainStatus  the revocation status of a certificate chain (M07)
GetCertificateStatus       the OCSP status of a certificate (M06)
NotifyEVChargingNeeds      will the CSMS send a charging profile (K15, K17 to K19)
NotifyEVChargingSchedule   is the schedule of the EV within the limits (K15)
NotifySettlement           the receipt of a payment (C21)
OpenPeriodicEventStream    does the CSMS accept the stream (N11)
PullDynamicScheduleUpdate  the limits of a dynamic charging profile (K28)
VatNumberValidation        is the VAT number valid (C18)
```

Each request carries the station id and the request that the Charging Station
sent, already checked against the spec. Each response carries the answer. The
engine fills currentTime of the BootNotificationResponse.

The package reference also explains:

- [Deadline and fallback](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/decider#hdr-Deadline_and_fallback)

## Example

A CSMS answers an AuthorizeRequest (use case C01) in its DeciderServiceServer:
Accepted for an idToken it knows, Unknown for any other. It registers the server
with decider.RegisterDeciderServiceServer and embeds
decider.UnimplementedDeciderServiceServer for the operations it does not answer;
the engine then sends the spec fallback for those.

```go
package main

import (
    "fmt"
    "strings"

    "github.com/evcorehq/ocppapi/ocpp21/decider"
    "github.com/evcorehq/ocppapi/ocpp21/messages"
    "github.com/evcorehq/ocppapi/ocpp21/types"
)

// The answers of the example.
const (
    accepted = types.
            AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_ACCEPTED
    unknown = types.
        AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_UNKNOWN
)

// A CSMS answers an AuthorizeRequest (use case C01) in its
// DeciderServiceServer: Accepted for an idToken it knows, Unknown for any
// other. It registers the server with decider.RegisterDeciderServiceServer and
// embeds decider.UnimplementedDeciderServiceServer for the operations it does
// not answer; the engine then sends the spec fallback for those.
func main() {
    // An idToken is not case-sensitive.
    known := map[string]bool{"04A2B3C4": true}

    authorize := func(
        req *decider.AuthorizeRequest,
    ) *decider.AuthorizeResponse {
        info := new(types.IdTokenInfoType)
        info.Status = unknown

        if known[strings.ToUpper(req.GetRequest().GetIdToken().GetIdToken())] {
            info.Status = accepted
        }

        response := new(messages.AuthorizeResponse)
        response.IdTokenInfo = info

        return &decider.AuthorizeResponse{Response: response}
    }

    for _, idToken := range []string{"04a2b3c4", "FFFFFFFF"} {
        request := new(messages.AuthorizeRequest)
        request.IdToken = &types.IdTokenType{
            IdToken:        idToken,
            Type:           "ISO14443",
            AdditionalInfo: nil,
            CustomData:     nil,
        }

        answer := authorize(&decider.AuthorizeRequest{
            StationId: "CS001", Request: request,
        })

        fmt.Println(idToken, answer.GetResponse().GetIdTokenInfo().GetStatus())
    }
}
```

Output:

```text
04a2b3c4 AUTHORIZATION_STATUS_ENUM_TYPE_ACCEPTED
FFFFFFFF AUTHORIZATION_STATUS_ENUM_TYPE_UNKNOWN
```

## Reference

| Name | What it is |
| --- | --- |
| [`DeciderServiceClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/decider#DeciderServiceClient) | DeciderServiceClient is the client API for DeciderService service. |
| [`DeciderServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/decider#DeciderServiceServer) | DeciderServiceServer is the server API for DeciderService service. |
| [`UnsafeDeciderServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/decider#UnsafeDeciderServiceServer) | UnsafeDeciderServiceServer may be embedded to opt out of forward compatibility for this service. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/decider).
This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[DeciderServiceServer]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp21/decider#DeciderServiceServer
