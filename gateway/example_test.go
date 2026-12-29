//go:build !functional && !integration

package gateway_test

import (
	"fmt"
	"net/http"
	"time"

	"github.com/evcorehq/ocppapi/gateway"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// The values that the examples share.
const (
	// gatewayNode is the name of a gateway node, from OCPP_GATEWAY_ID.
	gatewayNode = "gw-1"

	// firstFrame is the number of the first frame of a connection.
	firstFrame = 1

	// bootID is the run of the gateway node.
	bootID = "019b4a3c-5e00-7000-8000-000000000001"

	// ocpp16 is the subprotocol of OCPP 1.6J (OCPP-J 1.6 section 3.1.2).
	ocpp16 = "ocpp1.6"

	// operatorSlug names the operator: its stations connect to the subdomain
	// energia-sur of the gateway.
	operatorSlug = "energia-sur"
)

// A gateway node tells the core that a station asks to connect. The message
// goes to the destination of the core as the bytes of a CoreInput, with the key
// of the station.
func Example_connect() {
	connect := &gateway.GatewayMessage{
		StationId:    "CP001",
		ConnectionId: "019b4a3c-5e10-7c2a-9f3e-1d2c3b4a5f60",
		GatewayId:    gatewayNode,
		BootId:       bootID,
		Traceparent:  "",
		OperatorSlug: operatorSlug,
		Subprotocol:  "",
		Body: &gateway.GatewayMessage_Connect{
			Connect: &gateway.Connect{
				GatewayId:          "",
				Subprotocols:       []string{"ocpp2.0.1", ocpp16},
				Tls:                true,
				ClientCertificates: nil,
				Authorization:      "",
			},
		},
	}

	// The gateway writes the message to the queue.
	key := gateway.StationKey(connect.GetOperatorSlug(), connect.GetStationId())

	data, err := proto.Marshal(&gateway.CoreInput{
		Body: &gateway.CoreInput_GatewayMessage{GatewayMessage: connect},
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(gateway.CoreDestination, key)

	// The core reads it.
	var input gateway.CoreInput

	err = proto.Unmarshal(data, &input)
	if err != nil {
		fmt.Println(err)

		return
	}

	got := input.GetGatewayMessage()
	fmt.Println(got.GetStationId(), got.GetConnect().GetSubprotocols())
	// Output:
	// core station/energia-sur/cp001
	// CP001 [ocpp2.0.1 ocpp1.6]
}

// The core accepts the connection with the subprotocol it chose.
func Example_accept() {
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
	// Output: ocpp1.6
}

// The core refuses a station it does not know with HTTP 404, as OCPP-J 1.6
// section 3.2 says.
func Example_refuse() {
	msg := &gateway.CoreMessage{
		StationId:    "UNKNOWN",
		ConnectionId: "019b4a3c-5e10-7c2a-9f3e-1d2c3b4a5f62",
		GatewayId:    gatewayNode,
		Traceparent:  "",
		OperatorSlug: operatorSlug,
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

// The gateway passes a frame from the station to the core, byte for byte,
// with the time it read the frame.
func Example_frame() {
	msg := &gateway.GatewayMessage{
		StationId:    "CP004",
		ConnectionId: "019b4a3c-5e10-7c2a-9f3e-1d2c3b4a5f63",
		GatewayId:    gatewayNode,
		BootId:       bootID,
		Traceparent:  "",
		OperatorSlug: operatorSlug,
		Subprotocol:  ocpp16,
		Body: &gateway.GatewayMessage_Frame{
			Frame: &gateway.Frame{
				Data:       []byte(`[2,"19223201","Heartbeat",{}]`),
				ReceivedAt: timestamppb.New(receivedAt()),
				Number:     firstFrame,
			},
		},
	}

	fmt.Println(string(msg.GetFrame().GetData()))
	fmt.Println(msg.GetFrame().GetReceivedAt().AsTime().Format(time.RFC3339))
	// Output:
	// [2,"19223201","Heartbeat",{}]
	// 2026-12-21T13:00:00Z
}

// Each gateway node sends a heartbeat to the core every 10 seconds. The
// boot id changes when the node restarts, so the core can close the
// connections of the earlier run.
func Example_nodeHeartbeat() {
	beat := &gateway.NodeHeartbeat{
		GatewayId: gatewayNode,
		BootId:    bootID,
	}

	fmt.Println(beat.GetGatewayId(), beat.GetBootId())
	// Output: gw-1 019b4a3c-5e00-7000-8000-000000000001
}

// receivedAt is the time a gateway read a frame, for the examples.
func receivedAt() time.Time {
	at, err := time.Parse(time.RFC3339, "2026-12-21T13:00:00Z")
	if err != nil {
		panic(err)
	}

	return at
}

// The key keeps the messages of one station in order on the queue. A station
// identity ignores case.
func ExampleStationKey() {
	fmt.Println(gateway.StationKey("energia-sur", "CP001"))
	fmt.Println(gateway.StationKey("", "cp001"))
	// Output:
	// station/energia-sur/cp001
	// station/default/cp001
}

// The core answers to the run of the node that sent the message.
func ExampleNodeDestination() {
	fmt.Println(gateway.NodeDestination(gatewayNode, bootID))
	// Output: gateway/gw-1/019b4a3c-5e00-7000-8000-000000000001
}
