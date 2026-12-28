# ocpp201

```go
import "github.com/evcorehq/ocppapi/ocpp201"
```

Package ocpp201 groups the APIs of OCPP 2.0.1: the Command, Events, Data and
Decider APIs. Each is its own package:
[github.com/evcorehq/ocppapi/ocpp201/command],
[github.com/evcorehq/ocppapi/ocpp201/events],
[github.com/evcorehq/ocppapi/ocpp201/data],
[github.com/evcorehq/ocppapi/ocpp201/decider]. The messages that a Charging
Station starts are in [github.com/evcorehq/ocppapi/ocpp201/messages], and the
datatypes are in [github.com/evcorehq/ocppapi/ocpp201/types].

The APIs of OCPP 2.0.1 use the message and field names of the OCPP 2.0.1 spec.
They share no type with the other OCPP versions. They cover the messages of the
certification profiles Core and Advanced Security.

This package holds no code. Its tests check the shape of the APIs against the
JSON schemas of the spec (Part 3).

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201).
This package is part of [`ocppapi`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[github.com/evcorehq/ocppapi/ocpp201/command]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/command
[github.com/evcorehq/ocppapi/ocpp201/data]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/data
[github.com/evcorehq/ocppapi/ocpp201/decider]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/decider
[github.com/evcorehq/ocppapi/ocpp201/events]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/events
[github.com/evcorehq/ocppapi/ocpp201/messages]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/messages
[github.com/evcorehq/ocppapi/ocpp201/types]: https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp201/types
