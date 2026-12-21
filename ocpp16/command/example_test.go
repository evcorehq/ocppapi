//go:build !functional && !integration

package command_test

import (
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocppapi/ocpp16/command"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// connector is the connector to start the transaction on.
const connector = 1

// A CSMS asks Charge Point CP001 to start a transaction for idTag
// "04A2B3C4" on connector 1 (OCPP 1.6, section 5.11). A gRPC client passes
// the message to CommandServiceClient.RemoteStartTransaction. In JSON, as
// over REST, it uses the spec's field names.
func Example_remoteStartTransaction() {
	request := &command.RemoteStartTransactionRequest{
		StationId:       "CP001",
		ConnectorId:     proto.Int32(connector),
		IdTag:           "04A2B3C4",
		ChargingProfile: nil,
	}

	data, err := protojson.Marshal(request)
	if err != nil {
		fmt.Println(err)

		return
	}

	// protojson does not promise stable spacing, so print the fields
	// through encoding/json, which sorts them.
	var fields map[string]any

	err = json.Unmarshal(data, &fields)
	if err != nil {
		fmt.Println(err)

		return
	}

	out, err := json.Marshal(fields)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(out))
	// Output: {"connectorId":1,"idTag":"04A2B3C4","stationId":"CP001"}
}
