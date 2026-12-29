//go:build !functional && !integration

package gateway_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/evcorehq/ocppapi/gateway"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// The names that the tests share.
const (
	gatewayMessage protoreflect.Name = "GatewayMessage"
	coreMessage    protoreflect.Name = "CoreMessage"
	gatewayIDName                    = "gateway_id"
)

// message returns the descriptor of the named message of the contract.
//
//nolint:ireturn // protoreflect descriptors are interfaces.
func message(
	t *testing.T,
	name protoreflect.Name,
) protoreflect.MessageDescriptor {
	t.Helper()

	file := gateway.File_ocppapi_gateway_v1_gateway_proto

	desc := file.Messages().ByName(name)
	if desc == nil {
		t.Fatalf("message %s not found", name)
	}

	return desc
}

// bodyFields returns the names of the fields of the "body" oneof of the
// named message.
func bodyFields(t *testing.T, name protoreflect.Name) []string {
	t.Helper()

	body := message(t, name).Oneofs().ByName("body")
	if body == nil {
		t.Fatalf("message %s has no body oneof", name)
	}

	fields := body.Fields()
	names := make([]string, fields.Len())

	for i := range names {
		names[i] = string(fields.Get(i).Name())
	}

	return names
}

// The gateway sends three messages to the core: Connect, Frame and Closed.
func TestGatewayMessage_body(t *testing.T) {
	t.Parallel()

	got := bodyFields(t, gatewayMessage)
	want := []string{"connect", "frame", "closed"}

	if !slices.Equal(got, want) {
		t.Errorf("GatewayMessage body = %v, want %v", got, want)
	}
}

// The core sends four messages to the gateway: ConnectResult, Send, Close and
// FrameHandled.
func TestCoreMessage_body(t *testing.T) {
	t.Parallel()

	got := bodyFields(t, coreMessage)
	want := []string{"connect_result", "send", "close", "frame_handled"}

	if !slices.Equal(got, want) {
		t.Errorf("CoreMessage body = %v, want %v", got, want)
	}
}

// The core gets the messages about stations, the heartbeats, and its own.
func TestCoreInput_body(t *testing.T) {
	t.Parallel()

	got := bodyFields(t, "CoreInput")
	want := []string{"gateway_message", "node_heartbeat", "core_message"}

	if !slices.Equal(got, want) {
		t.Errorf("CoreInput body = %v, want %v", got, want)
	}
}

// Both envelopes carry the operator slug and the station id, which make the
// queue key, the connection id, the gateway node, and the trace context. A
// GatewayMessage carries also the agreed subprotocol, which picks the version
// engine, and the run of the node, which gets the answer. A number never
// changes, because messages wait in the queue during an update.
func TestEnvelopes_fields(t *testing.T) {
	t.Parallel()

	for name, want := range map[protoreflect.Name][]string{
		gatewayMessage: {
			"1 station_id", "2 connection_id", "6 gateway_id",
			"7 subprotocol", "8 traceparent", "9 operator_slug", "10 boot_id",
		},
		coreMessage: {
			"1 station_id", "2 connection_id", "6 gateway_id",
			"7 traceparent", "8 operator_slug",
		},
	} {
		got := envelope(message(t, name))
		slices.Sort(got)
		slices.Sort(want)

		if !slices.Equal(got, want) {
			t.Errorf("%s has the fields %q, want %q", name, got, want)
		}
	}
}

// envelope returns the number and the name of each field outside the body.
func envelope(message protoreflect.MessageDescriptor) []string {
	var found []string

	for index := range message.Fields().Len() {
		field := message.Fields().Get(index)
		if field.ContainingOneof() == nil {
			found = append(found,
				fmt.Sprintf("%d %s", field.Number(), field.Name()))
		}
	}

	return found
}

// Connect.gateway_id moved into the envelope. The field stays, deprecated,
// because the contract only grows.
func TestConnect_gatewayIDDeprecated(t *testing.T) {
	t.Parallel()

	field := message(t, "Connect").Fields().ByName(gatewayIDName)
	if field == nil {
		t.Fatal("Connect.gateway_id is gone; the contract only grows")
	}

	opts, ok := field.Options().(*descriptorpb.FieldOptions)
	if !ok || !opts.GetDeprecated() {
		t.Error("Connect.gateway_id is not marked deprecated")
	}
}

// A NodeHeartbeat names the node and the run of the node.
func TestNodeHeartbeat_fields(t *testing.T) {
	t.Parallel()

	want := []string{gatewayIDName, "boot_id"}
	fields := message(t, "NodeHeartbeat").Fields()
	got := make([]string, fields.Len())

	for i := range got {
		got[i] = string(fields.Get(i).Name())
	}

	if !slices.Equal(got, want) {
		t.Errorf("NodeHeartbeat fields = %v, want %v", got, want)
	}
}

// A Frame carries the time the gateway read it, so the core keeps the time of
// receipt (OCPP 1.6 section 6.47) when the frame waited in the queue.
func TestFrame_receivedAt(t *testing.T) {
	t.Parallel()

	field := message(t, "Frame").Fields().ByName("received_at")
	if field == nil {
		t.Fatal("Frame has no received_at")
	}

	if got := field.Message().FullName(); got != "google.protobuf.Timestamp" {
		t.Errorf("Frame.received_at is %s, want google.protobuf.Timestamp", got)
	}
}

// FrameHandled names a Frame by its number, so both have the same type.
func TestFrameHandled_number(t *testing.T) {
	t.Parallel()

	for _, name := range []protoreflect.Name{"Frame", "FrameHandled"} {
		field := message(t, name).Fields().ByName("number")
		if field == nil || field.Kind() != protoreflect.Uint64Kind {
			t.Errorf("%s has no uint64 number", name)
		}
	}
}
