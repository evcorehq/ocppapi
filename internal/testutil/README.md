# testutil

```go
import "github.com/evcorehq/ocppapi/internal/testutil"
```

Only this module can import this package.

Package testutil compares the protos with the official JSON schemas of the OCPP
messages, for the contract tests of the API packages.

## Reference

| Name | What it is |
| --- | --- |
| [`CheckDecider`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/testutil#CheckDecider) | CheckDecider checks the Decider API of OCPP 2.x. |
| [`CheckEvents`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/testutil#CheckEvents) | CheckEvents checks that the event has a body for each message of the proto file that a Charging Station starts, and for nothing else but the connection and a refused CALL. |
| [`CheckMessage`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/testutil#CheckMessage) | CheckMessage compares a message with the schema in the file: the same fields, with the JSON names of the spec, and what their comments say of them. |
| [`CheckMessages`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/testutil#CheckMessages) | CheckMessages compares the messages of a proto file with the JSON schemas in the folder (OCPP 2.x, Part 3). |
| [`CheckStationID`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/testutil#CheckStationID) | CheckStationID checks that every request of the only service of a proto file names the station in field 1, station_id. |
| [`EnumValues`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/testutil#EnumValues) | EnumValues returns the values of an enumeration in the JSON that package specjson writes, without UNSPECIFIED. |
| [`JSONType`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/testutil#JSONType) | JSONType returns the type in JSON Schema of one value of the field, in the JSON that package specjson writes. |
| [`MethodNames`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/testutil#MethodNames) | MethodNames returns the names of the RPCs of the only service of a proto file. |
| [`Methods`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/testutil#Methods) | Methods returns the RPCs of the only service of a proto file. |
| [`MinItems`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/testutil#MinItems) | MinItems returns the least length of a list field: 1, as in every list of the spec, or 0 for a list that may be empty. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/testutil).
This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
