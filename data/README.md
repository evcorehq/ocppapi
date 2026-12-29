# data

```go
import "github.com/evcorehq/ocppapi/data"
```

Package data is the Data API. The CSMS calls it to read the protocol state that
the charging stations reported and the engine stored:

```text
GetState           the last boot, the last status of each connector and the
                   newest meter values
GetTransaction     one transaction, with all that the station reported
ListTransactions   the transactions of a station, the newest first
ListVariables      the device model of a station (use case B07 of OCPP 2.x)
```

The engine does not translate a report. The state and the transactions have the
names and the fields of the OCPP version in which the station reported them:

```text
[github.com/evcorehq/ocppapi/ocpp16/data]    OCPP 1.6
[github.com/evcorehq/ocppapi/ocpp201/data]   OCPP 2.0.1
[github.com/evcorehq/ocppapi/ocpp21/data]    OCPP 2.1
```

The API changes nothing and sends nothing to a station. To follow the changes as
they happen, use the Events API.

The engine serves this API; this package holds the generated code only. The Go
code is generated from proto/ocppapi/data/v1/data.proto. Do not edit the .pb.go
files: change the proto and run "make proto".

## Example

Read every transaction of a station, the newest first. A list comes in pages:
pass the next_page_token of one page to get the next one, until it is empty.

```go
package main

import (
    "context"
    "fmt"

    "github.com/evcorehq/ocppapi/data"
    data21 "github.com/evcorehq/ocppapi/ocpp21/data"
    "google.golang.org/grpc"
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
    transaction := new(data21.Transaction)
    response := new(data.ListTransactionsResponse)
    response.Transactions = []*data.Transaction{
        {Transaction: &data.Transaction_Ocpp21{Ocpp21: transaction}},
    }

    if request.GetPageToken() == "" {
        transaction.TransactionId = "tx-2"
        response.NextPageToken = "page 2"
    } else {
        transaction.TransactionId = "tx-1"
    }

    return response, nil
}

// Read every transaction of a station, the newest first. A list comes in pages:
// pass the next_page_token of one page to get the next one, until it is empty.
func main() {
    var client data.DataServiceClient = engine{DataServiceClient: nil}

    request := new(data.ListTransactionsRequest)
    request.StationId = "CS001"

    for {
        page, err := client.ListTransactions(context.Background(), request)
        if err != nil {
            fmt.Println(err)

            return
        }

        for _, transaction := range page.GetTransactions() {
            fmt.Println("transaction",
                transaction.GetOcpp21().GetTransactionId())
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
transaction tx-2
transaction tx-1
```

## Reference

| Name | What it is |
| --- | --- |
| [`RegisterDataServiceHandler`](https://pkg.go.dev/github.com/evcorehq/ocppapi/data#RegisterDataServiceHandler) | RegisterDataServiceHandler registers the http handlers for service DataService to "mux". |
| [`RegisterDataServiceHandlerClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/data#RegisterDataServiceHandlerClient) | RegisterDataServiceHandlerClient registers the http handlers for service DataService to "mux". |
| [`RegisterDataServiceHandlerFromEndpoint`](https://pkg.go.dev/github.com/evcorehq/ocppapi/data#RegisterDataServiceHandlerFromEndpoint) | RegisterDataServiceHandlerFromEndpoint is same as RegisterDataServiceHandler but automatically dials to "endpoint" and closes the connection when "ctx" gets done. |
| [`RegisterDataServiceHandlerServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/data#RegisterDataServiceHandlerServer) | RegisterDataServiceHandlerServer registers the http handlers for service DataService to "mux". |
| [`DataServiceClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/data#DataServiceClient) | DataServiceClient is the client API for DataService service. |
| [`DataServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/data#DataServiceServer) | DataServiceServer is the server API for DataService service. |
| [`UnsafeDataServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/data#UnsafeDataServiceServer) | UnsafeDataServiceServer may be embedded to opt out of forward compatibility for this service. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/data).
This package is part of [`ocppapi`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
