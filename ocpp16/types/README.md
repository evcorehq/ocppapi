# types

```go
import "github.com/evcorehq/ocppapi/ocpp16/types"
```

Package types holds the OCPP 1.6 data types (OCPP 1.6, chapter 7) that the
Command, Events and Decider APIs share, such as [IdTagInfo], [ChargingProfile]
and [MeterValue], and their enumerations.

The names follow the spec. A proto field "id_tag" has the JSON name "idTag", as
in the spec. An enum value is the spec value in upper snake case after the enum
name: [AuthorizationStatus] "ConcurrentTx" is
[AuthorizationStatus_AUTHORIZATION_STATUS_CONCURRENT_TX]. The zero value of
every enum is UNSPECIFIED, which is never a spec value; on an optional field it
means "not sent".

The spec's own types map as follows:

```text
Spec          Here
integer       int32
decimal       string, the decimal text, never a float
dateTime      google.protobuf.Timestamp
CiString      string
optional      proto3 optional field or message field
```

This package describes shape only. The engine checks every value against the
spec when it converts it to the types of github.com/evcorehq/ocpp16types.

The Go code in this package is generated from
proto/ocppapi/ocpp16/types/v1/types.proto. Do not edit the .pb.go file: change
the proto and run "make proto".

## Example

The enum values have the name of the enum in front. The zero value of each enum
is UNSPECIFIED: on an optional field it means "not sent".

```go
info := new(types.IdTagInfo)
fmt.Println(info.GetStatus())

info.Status = types.
    AuthorizationStatus_AUTHORIZATION_STATUS_CONCURRENT_TX
fmt.Println(info.GetStatus())
```

Output:

```text
AUTHORIZATION_STATUS_UNSPECIFIED
AUTHORIZATION_STATUS_CONCURRENT_TX
```

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/types).
This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[AuthorizationStatus]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/types#AuthorizationStatus
[AuthorizationStatus_AUTHORIZATION_STATUS_CONCURRENT_TX]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/types#AuthorizationStatus_AUTHORIZATION_STATUS_CONCURRENT_TX
[ChargingProfile]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/types#ChargingProfile
[IdTagInfo]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/types#IdTagInfo
[MeterValue]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/types#MeterValue
