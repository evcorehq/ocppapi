//go:build !unit && !integration

package ocpp201_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocppapi/internal/testutil"
	"github.com/evcorehq/ocppapi/ocpp201/decider"
	"github.com/evcorehq/ocppapi/ocpp201/events"
	"github.com/evcorehq/ocppapi/ocpp201/messages"
	"google.golang.org/protobuf/reflect/protoreflect"
)

const (
	// The only service of each proto file.
	firstService = 0
	// The field that names the Charging Station in every request.
	stationIDField protoreflect.FieldNumber = 1
	// The end of the name of a request.
	requestSuffix = "Request"
)

// Each message that a Charging Station starts, and its answer, has the fields
// of its JSON schema (Part 3).
func TestMessages_schemas(t *testing.T) {
	t.Parallel()

	list := messages.File_ocppapi_ocpp201_messages_v1_messages_proto.Messages()
	for index := range list.Len() {
		message := list.Get(index)

		testutil.CheckMessage(t, "../internal/schemas/ocpp201/"+
			string(message.Name())+".json", message, nil)
	}
}

// Every request of the Decider API names the Charging
// Station in field 1, station_id (Part 4, section 3.1.1).
func TestRequests_stationID(t *testing.T) {
	t.Parallel()

	methods := decider.File_ocppapi_ocpp201_decider_v1_decider_proto.
		Services().Get(firstService).Methods()
	for index := range methods.Len() {
		input := methods.Get(index).Input()

		field := input.Fields().ByNumber(stationIDField)
		if field == nil || field.Name() != "station_id" ||
			field.Kind() != protoreflect.StringKind {
			t.Errorf("%s: field 1 is not station_id", input.FullName())
		}
	}
}

// The CSMS learns of every message that a Charging Station starts from the
// Events API, except the ones that report nothing: Heartbeat, and the messages
// that only ask the Decider. The other bodies tell of the connection and of a
// refused CALL.
func TestEvent_bodies(t *testing.T) {
	t.Parallel()

	bodies := new(events.Event).ProtoReflect().Descriptor().Oneofs().
		ByName("body").Fields()

	got := make([]string, bodies.Len())

	for index := range got {
		got[index] = strings.TrimSuffix(
			string(bodies.Get(index).Message().Name()), requestSuffix,
		)
	}

	want := []string{"Connected", "Disconnected", "CallRefused"}

	list := messages.File_ocppapi_ocpp201_messages_v1_messages_proto.Messages()
	for index := range list.Len() {
		name, isRequest := strings.CutSuffix(
			string(list.Get(index).Name()), requestSuffix,
		)
		if isRequest && !slices.Contains(
			[]string{
				"Authorize", "Get15118EVCertificate", "GetCertificateStatus",
				"Heartbeat", "SignCertificate",
			},
			name,
		) {
			want = append(want, name)
		}
	}

	slices.Sort(got)
	slices.Sort(want)

	if !slices.Equal(got, want) {
		t.Errorf("Event bodies = %v, want %v", got, want)
	}
}
