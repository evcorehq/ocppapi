//go:build !unit && !integration

package command_test

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/ocpp21/types"
	"google.golang.org/grpc"
)

const (
	evse          = 1
	remoteStartID = 42
)

// engine stands in for the client of a real engine, which
// command.NewCommandServiceClient returns. Its station speaks OCPP 1.6.
type engine struct {
	command.CommandServiceClient
}

// RequestStartTransaction returns the answer of the station.
func (engine) RequestStartTransaction(
	context.Context, *command.RequestStartTransactionRequest,
	...grpc.CallOption,
) (*command.RequestStartTransactionResponse, error) {
	response := new(command.RequestStartTransactionResponse)
	response.Status = types.
		//nolint:revive // the name has no shorter form
		RequestStartStopStatusEnumType_REQUEST_START_STOP_STATUS_ENUM_TYPE_ACCEPTED
	response.Exchange = &command.Exchange{
		OcppVersion: "1.6",
		Action:      "RemoteStartTransaction",
		Request:     `{"connectorId":1,"idTag":"04E91C5A"}`,
		Response:    `{"status":"Accepted"}`,
		Omitted:     []string{"idToken.type", "remoteStartId"},
	}

	return response, nil
}

// Start a transaction. The request is the same for each OCPP version, and the
// response shows the messages as they went over the wire. This station speaks
// OCPP 1.6, so it got a RemoteStartTransaction.
func Example_requestStartTransaction() {
	var client command.CommandServiceClient = engine{CommandServiceClient: nil}

	request := new(command.RequestStartTransactionRequest)
	request.StationId = "CP001"
	request.EvseId = new(int32(evse))
	request.RemoteStartId = remoteStartID
	request.IdToken = new(types.IdTokenType)
	request.IdToken.IdToken = "04E91C5A"
	request.IdToken.Type = "ISO14443"

	response, err := client.RequestStartTransaction(
		context.Background(), request,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	exchange := response.GetExchange()
	fmt.Println("OCPP", exchange.GetOcppVersion(), exchange.GetAction())
	fmt.Println("sent", exchange.GetRequest())
	fmt.Println("got", exchange.GetResponse())
	fmt.Println("not sent", exchange.GetOmitted())
	// Output:
	// OCPP 1.6 RemoteStartTransaction
	// sent {"connectorId":1,"idTag":"04E91C5A"}
	// got {"status":"Accepted"}
	// not sent [idToken.type remoteStartId]
}
