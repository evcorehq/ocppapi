//go:build !functional && !integration

package gateway_test

import (
	"fmt"
	"net/http"

	"github.com/evcorehq/ocppapi/gateway"
	"google.golang.org/protobuf/proto"
)

// A gateway node tells the core that a station asks to connect. The message
// goes through the queue as bytes, keyed by the station id.
func Example_connect() {
	msg := &gateway.GatewayMessage{
		StationId:    "CP001",
		ConnectionId: "c-7f3a",
		Body: &gateway.GatewayMessage_Connect{
			Connect: &gateway.Connect{
				GatewayId:          "gw-1",
				Subprotocols:       []string{"ocpp2.0.1", "ocpp1.6"},
				Tls:                true,
				ClientCertificates: nil,
				Authorization:      "",
			},
		},
	}

	data, err := proto.Marshal(msg)
	if err != nil {
		fmt.Println(err)

		return
	}

	var got gateway.GatewayMessage

	err = proto.Unmarshal(data, &got)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(got.GetStationId(), got.GetConnect().GetSubprotocols())
	// Output: CP001 [ocpp2.0.1 ocpp1.6]
}

// The core accepts the connection with the subprotocol it chose.
func Example_accept() {
	msg := &gateway.CoreMessage{
		StationId:    "CP002",
		ConnectionId: "c-2",
		Body: &gateway.CoreMessage_ConnectResult{
			ConnectResult: &gateway.ConnectResult{
				Result: &gateway.ConnectResult_Accepted{
					Accepted: &gateway.Accepted{Subprotocol: "ocpp1.6"},
				},
			},
		},
	}

	fmt.Println(msg.GetConnectResult().GetAccepted().GetSubprotocol())
	// Output: ocpp1.6
}

// The core refuses a station it does not know with HTTP 404, as OCPP-J 1.6
// section 3.2 says.
func Example_refuse() {
	msg := &gateway.CoreMessage{
		StationId:    "UNKNOWN",
		ConnectionId: "c-81b2",
		Body: &gateway.CoreMessage_ConnectResult{
			ConnectResult: &gateway.ConnectResult{
				Result: &gateway.ConnectResult_Refused{
					Refused: &gateway.Refused{
						HttpStatus: http.StatusNotFound,
					},
				},
			},
		},
	}

	fmt.Println(msg.GetConnectResult().GetRefused().GetHttpStatus())
	// Output: 404
}

// The gateway passes a frame from the station to the core, byte for byte.
func Example_frame() {
	msg := &gateway.GatewayMessage{
		StationId:    "CP004",
		ConnectionId: "c-4",
		Body: &gateway.GatewayMessage_Frame{
			Frame: &gateway.Frame{
				Data: []byte(`[2,"19223201","Heartbeat",{}]`),
			},
		},
	}

	fmt.Println(string(msg.GetFrame().GetData()))
	// Output: [2,"19223201","Heartbeat",{}]
}
