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
| [`CheckMessage`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/testutil#CheckMessage) | CheckMessage compares a message with the schema in the file: the same fields, with the JSON names of the spec. |
| [`EnumValues`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/testutil#EnumValues) | EnumValues returns the values of an enumeration in the JSON that package specjson writes, without UNSPECIFIED. |
| [`JSONType`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/testutil#JSONType) | JSONType returns the type in JSON Schema of one value of the field, in the JSON that package specjson writes. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/testutil).
This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
