# types

```go
import "github.com/evcorehq/ocppapi/ocpp201/types"
```

Package types holds the OCPP 2.0.1 datatypes and enumerations (Edition 4, Part
2, Datatypes) that the APIs share, such as [IdTokenType], [ComponentType] and
[MeterValueType].

The names follow the spec. A proto field "id_token" has the JSON name "idToken",
as in the spec. An enum value is the spec value in upper snake case after the
enum name: "ConcurrentTx" of [AuthorizationStatusEnumType] is
[AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_CONCURRENT_TX]. The
zero value of every enum is UNSPECIFIED, which is never a spec value; on an
optional field it means "not sent".

The spec's own types map as follows:

```text
Spec                       Here
integer                    int32
decimal                    string, the decimal text, never a float
dateTime                   google.protobuf.Timestamp
string, identifierString   string
CustomDataType, anyType    string, the JSON text
optional                   proto3 optional field or message field
```

Two options let a program convert a message to the JSON of the spec and back
without a table of its own: [E_SpecValue] on an enum value holds the spec value,
for example "L1-N", and [E_Encoding] on a string field tells that the text is a
decimal or JSON.

This package describes shape only. The engine checks every value against the
spec when it converts it to the types of github.com/evcorehq/ocpp201types.

The Go code in this package is generated from
proto/ocppapi/ocpp201/types/v1/types.proto. Do not edit the .pb.go file: change
the proto and run "make proto".

## Example

The option spec_value holds the value of the spec.

```go
phase := types.PhaseEnumType_PHASE_ENUM_TYPE_L1_N

value := phase.Descriptor().Values().ByNumber(phase.Number())
fmt.Println(proto.GetExtension(value.Options(), types.E_SpecValue))
```

Output:

```text
L1-N
```

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/types).
This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[AuthorizationStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/types#AuthorizationStatusEnumType
[AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_CONCURRENT_TX]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/types#AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_CONCURRENT_TX
[ComponentType]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/types#ComponentType
[E_Encoding]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/types#E_Encoding
[E_SpecValue]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/types#E_SpecValue
[IdTokenType]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/types#IdTokenType
[MeterValueType]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/types#MeterValueType
