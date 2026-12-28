//go:build !functional && !integration

package gateway_test

import (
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

// The envelope fields that every message carries.
const (
	stationIDField    protoreflect.FieldNumber = 1
	connectionIDField protoreflect.FieldNumber = 2
	gatewayIDField    protoreflect.FieldNumber = 6
	subprotocolField  protoreflect.FieldNumber = 7
	gatewayTraceField protoreflect.FieldNumber = 8
	coreTraceField    protoreflect.FieldNumber = 7
	gatewaySlugField  protoreflect.FieldNumber = 9
	coreSlugField     protoreflect.FieldNumber = 8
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

	got := bodyFields(t, "GatewayMessage")
	want := []string{"connect", "frame", "closed"}

	if !slices.Equal(got, want) {
		t.Errorf("GatewayMessage body = %v, want %v", got, want)
	}
}

// The core sends four messages to the gateway: ConnectResult, Send, Close and
// FrameHandled.
func TestCoreMessage_body(t *testing.T) {
	t.Parallel()

	got := bodyFields(t, "CoreMessage")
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

// Both envelopes carry the station id, which is the queue key, and the
// connection id.
func TestEnvelopes_keys(t *testing.T) {
	t.Parallel()

	for _, name := range []protoreflect.Name{"GatewayMessage", "CoreMessage"} {
		fields := message(t, name).Fields()

		station := fields.ByNumber(stationIDField)
		if station == nil || station.Name() != "station_id" {
			t.Errorf("%s: field %d is not station_id", name, stationIDField)
		}

		conn := fields.ByNumber(connectionIDField)
		if conn == nil || conn.Name() != "connection_id" {
			t.Errorf("%s: field %d is not connection_id",
				name, connectionIDField)
		}
	}
}

// fieldName returns the name of the field with the given number of the named
// message, or "" when it has none.
func fieldName(
	t *testing.T,
	name protoreflect.Name,
	number protoreflect.FieldNumber,
) protoreflect.Name {
	t.Helper()

	field := message(t, name).Fields().ByNumber(number)
	if field == nil {
		return ""
	}

	return field.Name()
}

// Both envelopes name the gateway node, so the queue can route a
// CoreMessage and the core can rebuild a station's state from any
// GatewayMessage.
func TestEnvelopes_gatewayID(t *testing.T) {
	t.Parallel()

	for _, name := range []protoreflect.Name{gatewayMessage, coreMessage} {
		got := fieldName(t, name, gatewayIDField)
		if got != gatewayIDName {
			t.Errorf("%s: field %d = %q, want gateway_id",
				name, gatewayIDField, got)
		}
	}
}

// A GatewayMessage carries the agreed subprotocol, which picks the version
// engine.
func TestGatewayMessage_subprotocol(t *testing.T) {
	t.Parallel()

	got := fieldName(t, gatewayMessage, subprotocolField)
	if got != "subprotocol" {
		t.Errorf("GatewayMessage field %d = %q, want subprotocol",
			subprotocolField, got)
	}
}

// Both envelopes carry the trace context, so a trace crosses the queue in both
// directions.
func TestEnvelopes_traceparent(t *testing.T) {
	t.Parallel()

	for name, number := range map[protoreflect.Name]protoreflect.FieldNumber{
		gatewayMessage: gatewayTraceField,
		coreMessage:    coreTraceField,
	} {
		got := fieldName(t, name, number)
		if got != "traceparent" {
			t.Errorf("%s field %d = %q, want traceparent", name, number, got)
		}
	}
}

// Both envelopes name the operator, because a station id is unique only for
// one operator.
func TestEnvelopes_operatorSlug(t *testing.T) {
	t.Parallel()

	for name, number := range map[protoreflect.Name]protoreflect.FieldNumber{
		gatewayMessage: gatewaySlugField,
		coreMessage:    coreSlugField,
	} {
		got := fieldName(t, name, number)
		if got != "operator_slug" {
			t.Errorf("%s field %d = %q, want operator_slug", name, number, got)
		}
	}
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
