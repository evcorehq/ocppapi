//go:build !unit && !integration

package data_test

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
func Example_everyPage() {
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
	// Output:
	// transaction 2
	// transaction 1
}
