//go:build !unit && !integration

package data_test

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
func Example_everyPage() {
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
	// Output:
	// transaction tx-2
	// transaction tx-1
}
