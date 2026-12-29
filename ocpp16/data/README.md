# data

```go
import "github.com/evcorehq/ocppapi/ocpp16/data"
```

Package data holds the state that the Charge Points of OCPP 1.6 reported. The
Data API, [github.com/evcorehq/ocppapi/data], returns it:

```text
[ChargePoint]   the last BootNotification (OCPP 1.6, section 4.2) and, for
                each connector, the last StatusNotification (section 4.9)
                and meter value (section 4.7)
[Transaction]   one transaction (section 3.6), with its meter values
```

This package holds the generated code only. The Go code is generated from
proto/ocppapi/ocpp16/data/v1/data.proto. Do not edit the .pb.go files: change
the proto and run "make proto".

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/data).
This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[github.com/evcorehq/ocppapi/data]: https://pkg.go.dev/github.com/evcorehq/ocppapi/data
