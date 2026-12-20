//go:build !functional && !integration

package gateway_test

import (
	"slices"
	"testing"

	"github.com/evcorehq/ocppapi/gateway"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// The envelope fields that every message carries.
const (
	stationIDField    protoreflect.FieldNumber = 1
	connectionIDField protoreflect.FieldNumber = 2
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

// The core sends three messages to the gateway: ConnectResult, Send and
// Close.
func TestCoreMessage_body(t *testing.T) {
	t.Parallel()

	got := bodyFields(t, "CoreMessage")
	want := []string{"connect_result", "send", "close"}

	if !slices.Equal(got, want) {
		t.Errorf("CoreMessage body = %v, want %v", got, want)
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
