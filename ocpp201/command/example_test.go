//go:build !functional && !integration

package command_test

import (
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocppapi/ocpp201/command"
	"github.com/evcorehq/ocppapi/ocpp201/types"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// The EVSE to charge on, and the id that the CSMS gives to its request.
const (
	evse          = 1
	remoteStartID = 42
)

// A CSMS asks Charging Station CS001 to start a transaction for idToken
// "04A2B3C4" on EVSE 1. A gRPC client passes the message to
// CommandServiceClient.RequestStartTransaction. In JSON, as over REST, it uses
// the spec's field names.
func Example_requestStartTransaction() {
	request := &command.RequestStartTransactionRequest{
		StationId:    "CS001",
		EvseId:       proto.Int32(evse),
		GroupIdToken: nil,
		IdToken: &types.IdTokenType{
			AdditionalInfo: nil,
			IdToken:        "04A2B3C4",
			Type:           types.IdTokenEnumType_ID_TOKEN_ENUM_TYPE_ISO14443,
			CustomData:     nil,
		},
		RemoteStartId:   remoteStartID,
		ChargingProfile: nil,
		CustomData:      nil,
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

	out, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(out))
	// Output:
	// {
	//   "evseId": 1,
	//   "idToken": {
	//     "idToken": "04A2B3C4",
	//     "type": "ID_TOKEN_ENUM_TYPE_ISO14443"
	//   },
	//   "remoteStartId": 42,
	//   "stationId": "CS001"
	// }
}
