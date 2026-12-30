# schemas

```go
import "github.com/evcorehq/ocppapi/internal/schemas"
```

Only this module can import this package.

Package schemas holds the official JSON schemas of the OCPP messages, and checks
a request against the one of its message.

The files are the ones of the Open Charge Alliance: OCPP 1.6 with its Security
Whitepaper, OCPP 2.0.1 (Part 3) and OCPP 2.1 (Part 3).

## Reference

| Name | What it is |
| --- | --- |
| [`CheckRequest`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/schemas#CheckRequest) | CheckRequest checks the payload of a request against the schema of its OCPP version: "1.6", "2.0.1" or "2.1". |
| [`Error`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/schemas#Error) | Error is a field that breaks a schema. |
| [`ErrUnknown`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/schemas#ErrUnknown) | ErrUnknown is a field that the message does not have. |
| [`ErrValue`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/schemas#ErrValue) | ErrValue is a text that is not a value of the enumeration. |
| [`ErrRequired`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/schemas#ErrRequired) | ErrRequired is a required field that is not there. |
| [`ErrNoSchema`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/schemas#ErrNoSchema) | ErrNoSchema tells that the OCPP version does not have the request. |
| [`ErrPayload`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/schemas#ErrPayload) | ErrPayload is text after the JSON object of the payload. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/schemas).
This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
