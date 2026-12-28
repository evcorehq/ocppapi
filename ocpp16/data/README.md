# data

```go
import "github.com/evcorehq/ocppapi/ocpp16/data"
```

Package data is the Data API of OCPP 1.6. The CSMS calls it to read the protocol
state that the Charge Points reported and the engine stored:

```text
GetChargePoint     the last BootNotification (OCPP 1.6, section 4.2) and,
                   for each connector, the last StatusNotification
                   (section 4.9) and meter value (section 4.7)
GetTransaction     one transaction (section 3.6), with its meter values
ListTransactions   the transactions of a Charge Point, the newest first
```

The API changes nothing and sends nothing to a Charge Point. To follow the
changes as they happen, use the Events API.

The engine serves this API; this package holds the generated code only. The Go
code is generated from proto/ocppapi/ocpp16/data/v1/data.proto. Do not edit the
.pb.go files: change the proto and run "make proto".

## Example

Read every transaction of a station, the newest first. A list comes in pages:
pass the next_page_token of one page to get the next one, until it is empty.

```go
package main

import (
    "context"
    "fmt"

    "github.com/evcorehq/ocppapi/ocpp16/data"
    "google.golang.org/grpc"
)

// The two transactions of the example.
const (
    older = 1
    newer = 2
)

// engine stands in for the client of a real engine, which
// data.NewDataServiceClient returns. It has two pages with one transaction.
type engine struct {
    data.DataServiceClient
}

// ListTransactions returns the page that the request asks for.
func (engine) ListTransactions(
    _ context.Context,
    request *data.ListTransactionsRequest,
    _ ...grpc.CallOption,
) (*data.ListTransactionsResponse, error) {
    transaction := new(data.Transaction)
    response := &data.ListTransactionsResponse{
        Transactions:  []*data.Transaction{transaction},
        NextPageToken: "",
    }

    if request.GetPageToken() == "" {
        transaction.TransactionId = newer
        response.NextPageToken = "page 2"
    } else {
        transaction.TransactionId = older
    }

    return response, nil
}

// Read every transaction of a station, the newest first. A list comes in pages:
// pass the next_page_token of one page to get the next one, until it is empty.
func main() {
    var client data.DataServiceClient = engine{DataServiceClient: nil}

    request := new(data.ListTransactionsRequest)
    request.StationId = "CP001"

    for {
        page, err := client.ListTransactions(context.Background(), request)
        if err != nil {
            fmt.Println(err)

            return
        }

        for _, transaction := range page.GetTransactions() {
            fmt.Println("transaction", transaction.GetTransactionId())
        }

        if page.GetNextPageToken() == "" {
            return
        }

        request.PageToken = page.GetNextPageToken()
    }
}
```

Output:

```text
transaction 2
transaction 1
```

## Reference

| Name | What it is |
| --- | --- |
| [`RegisterDataServiceHandler`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/data#RegisterDataServiceHandler) | RegisterDataServiceHandler registers the http handlers for service DataService to "mux". |
| [`RegisterDataServiceHandlerClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/data#RegisterDataServiceHandlerClient) | RegisterDataServiceHandlerClient registers the http handlers for service DataService to "mux". |
| [`RegisterDataServiceHandlerFromEndpoint`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/data#RegisterDataServiceHandlerFromEndpoint) | RegisterDataServiceHandlerFromEndpoint is same as RegisterDataServiceHandler but automatically dials to "endpoint" and closes the connection when "ctx" gets done. |
| [`RegisterDataServiceHandlerServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/data#RegisterDataServiceHandlerServer) | RegisterDataServiceHandlerServer registers the http handlers for service DataService to "mux". |
| [`DataServiceClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/data#DataServiceClient) | DataServiceClient is the client API for DataService service. |
| [`DataServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/data#DataServiceServer) | DataServiceServer is the server API for DataService service. |
| [`UnsafeDataServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/data#UnsafeDataServiceServer) | UnsafeDataServiceServer may be embedded to opt out of forward compatibility for this service. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/ocpp16/data).
This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
