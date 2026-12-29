//go:build !functional && !integration

package translate_test

import (
	"errors"
	"fmt"

	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/ocpp21/types"
	"github.com/evcorehq/ocppapi/translate"
)

// One request gives the message of the version that the station speaks.
func ExampleNew() {
	const evse, remoteStartID = 1, 42

	request := new(command.RequestStartTransactionRequest)
	request.StationId = "CP001"
	request.EvseId = new(int32(evse))
	request.RemoteStartId = remoteStartID
	request.IdToken = new(types.IdTokenType)
	request.IdToken.IdToken = "04E91C5A"
	request.IdToken.Type = "ISO14443"

	for _, version := range []translate.Version{
		translate.OCPP16, translate.OCPP21,
	} {
		call, err := translate.New(version, request)
		if err != nil {
			fmt.Println(err)

			return
		}

		fmt.Println("OCPP", version, call.Action)
		fmt.Println(string(call.Payload), call.Omitted)
	}
	// Output:
	// OCPP 1.6 RemoteStartTransaction
	// {"connectorId":1,"idTag":"04E91C5A"} [idToken.type remoteStartId]
	// OCPP 2.1 RequestStartTransaction
	// {"evseId":1,"idToken":{"idToken":"04E91C5A","type":"ISO14443"},"remoteStartId":42} []
}

// New refuses a value that the version cannot express, and names its field.
func ExampleFieldError() {
	request := new(command.ResetRequest)
	request.StationId = "CP001"
	request.Type = command.ResetEnumType_RESET_ENUM_TYPE_ON_IDLE

	_, err := translate.New(translate.OCPP16, request)

	refused, ok := errors.AsType[*translate.FieldError](err)
	if ok {
		fmt.Println("OCPP", refused.Version, "refuses", refused.Field)
	}
	// Output:
	// OCPP 1.6 refuses type
}

// The answer of the station becomes the response of the API. The exchange
// shows the messages as they went over the wire.
func ExampleCall_Response() {
	request := new(command.GetLocalListVersionRequest)
	request.StationId = "CP001"

	call, err := translate.New(translate.OCPP16, request)
	if err != nil {
		fmt.Println(err)

		return
	}

	response := new(command.GetLocalListVersionResponse)

	err = call.Response([]byte(`{"listVersion":12}`), response)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("versionNumber", response.GetVersionNumber())
	fmt.Println("station said", response.GetExchange().GetResponse())
	// Output:
	// versionNumber 12
	// station said {"listVersion":12}
}
