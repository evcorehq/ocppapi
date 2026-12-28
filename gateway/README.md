# gateway

```go
import "github.com/evcorehq/ocppapi/gateway"
```

Package gateway is the gateway contract: the messages that join an OCPP-J
gateway, which holds the charging station sockets, to the core, which runs the
OCPP sessions.

The gateway moves raw text only. It never parses OCPP. The core decides
everything that OCPP decides: whether a station may connect, which subprotocol
it uses, and what goes on the wire.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocppapi/gateway#hdr-Messages)
- [Transport](https://pkg.go.dev/github.com/evcorehq/ocppapi/gateway#hdr-Transport)
- [Connection ids](https://pkg.go.dev/github.com/evcorehq/ocppapi/gateway#hdr-Connection_ids)

## Example

The core accepts the connection with the subprotocol it chose.

```go
package main

import (
    "fmt"

    "github.com/evcorehq/ocppapi/gateway"
)

// The values that the examples share.
const (
    gatewayNode = "gw-1"

    ocpp16 = "ocpp1.6"

    operatorSlug = "energia-sur"
)

func main() {
    msg := &gateway.CoreMessage{
        StationId:    "CP002",
        ConnectionId: "019b4a3c-5e10-7c2a-9f3e-1d2c3b4a5f61",
        GatewayId:    gatewayNode,
        Traceparent:  "",
        OperatorSlug: operatorSlug,
        Body: &gateway.CoreMessage_ConnectResult{
            ConnectResult: &gateway.ConnectResult{
                Result: &gateway.ConnectResult_Accepted{
                    Accepted: &gateway.Accepted{Subprotocol: ocpp16},
                },
            },
        },
    }

    fmt.Println(msg.GetConnectResult().GetAccepted().GetSubprotocol())
}
```

Output:

```text
ocpp1.6
```

## Reference

| Name | What it is |
| --- | --- |
| [`NodeDestination`](https://pkg.go.dev/github.com/evcorehq/ocppapi/gateway#NodeDestination) | NodeDestination returns the queue destination that one run of a gateway node reads. |
| [`NodeKey`](https://pkg.go.dev/github.com/evcorehq/ocppapi/gateway#NodeKey) | NodeKey returns the queue key of the heartbeats of a gateway node. |
| [`StationKey`](https://pkg.go.dev/github.com/evcorehq/ocppapi/gateway#StationKey) | StationKey returns the queue key of every message of a station: the slug of its operator and its identity. |
| [`CoreDestination`](https://pkg.go.dev/github.com/evcorehq/ocppapi/gateway#CoreDestination) | CoreDestination is the queue destination that all core instances read together. |
| [`DefaultOperator`](https://pkg.go.dev/github.com/evcorehq/ocppapi/gateway#DefaultOperator) | DefaultOperator is the slug that an empty operator slug means. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/gateway).
This package is part of [`ocppapi`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
