# decider

```go
import "github.com/evcorehq/ocppapi/ocpp16/decider"
```

Package decider is the Decider API of OCPP 1.6. The CSMS implements the
[DeciderServiceServer], and the engine calls it for the business answers of the
Central System (decision D7, ADR 0016 in evcorehq/ocpp):

```text
BootNotification   is the Charge Point accepted (OCPP 1.6, section 4.2)
Authorize          may this idTag charge (OCPP 1.6, section 4.1)
StartTransaction   idTagInfo of the starting idTag (OCPP 1.6, section 4.8)
StopTransaction    idTagInfo of the stopping idTag (OCPP 1.6, section 4.10)
DataTransfer       the answer to vendor data (OCPP 1.6, section 4.3)
SignCertificate    can the CSMS get this certificate signed (OCPP 1.6 Security Whitepaper, use cases A02 and A03)
```

Each request carries the station id and the fields of the .req message, already
checked against the spec. Each response carries only the business part of the
.conf message. The engine fills the rest: currentTime of BootNotification.conf
and the transactionId of StartTransaction.conf.

The package reference also explains:

- [Deadline and fallback](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/decider#hdr-Deadline_and_fallback)

## Example

A CSMS answers Authorize.req (OCPP 1.6, section 4.1) in its
DeciderServiceServer: Accepted for an idTag it knows, Invalid for any other. It
registers the server with decider.RegisterDeciderServiceServer and embeds
decider.UnimplementedDeciderServiceServer for the operations it does not answer;
the engine then sends the spec fallback for those.

```go
// An idTag has no upper and lower case (section 7.28).
known := map[string]bool{"04A2B3C4": true}

type (
    request  = decider.AuthorizeRequest
    response = decider.AuthorizeResponse
)

authorize := func(req *request) *response {
    status := types.AuthorizationStatus_AUTHORIZATION_STATUS_INVALID
    if known[strings.ToUpper(req.GetIdTag())] {
        status = types.AuthorizationStatus_AUTHORIZATION_STATUS_ACCEPTED
    }

    return &response{
        IdTagInfo: &types.IdTagInfo{
            ExpiryDate:  nil,
            ParentIdTag: nil,
            Status:      status,
        },
    }
}

for _, idTag := range []string{"04A2B3C4", "04a2b3c4", "FFFFFFFF"} {
    answer := authorize(&request{StationId: "CP001", IdTag: idTag})

    fmt.Println(idTag, answer.GetIdTagInfo().GetStatus())
}
```

Output:

```text
04A2B3C4 AUTHORIZATION_STATUS_ACCEPTED
04a2b3c4 AUTHORIZATION_STATUS_ACCEPTED
FFFFFFFF AUTHORIZATION_STATUS_INVALID
```

## Reference

| Name | What it is |
| --- | --- |
| [`DeciderServiceClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/decider#DeciderServiceClient) | DeciderServiceClient is the client API for DeciderService service. |
| [`DeciderServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/decider#DeciderServiceServer) | DeciderServiceServer is the server API for DeciderService service. |
| [`UnsafeDeciderServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/decider#UnsafeDeciderServiceServer) | UnsafeDeciderServiceServer may be embedded to opt out of forward compatibility for this service. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/decider).
This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[DeciderServiceServer]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/decider#DeciderServiceServer
