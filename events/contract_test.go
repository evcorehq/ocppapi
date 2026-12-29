//go:build !functional && !integration

package events_test

import (
	"testing"

	"github.com/evcorehq/ocppapi/events"
	events16 "github.com/evcorehq/ocppapi/ocpp16/events"
	events201 "github.com/evcorehq/ocppapi/ocpp201/events"
	events21 "github.com/evcorehq/ocppapi/ocpp21/events"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

const (
	eventID   = "e-1"
	stationID = "CS001"
	// firstField is the number of event_id. station_id is the next one.
	firstField = 1
)

// The Events API is one stream.
func TestSubscribe_stream(t *testing.T) {
	t.Parallel()

	method := events.File_ocppapi_events_v1_events_proto.Services().
		ByName("EventsService").Methods().ByName("Subscribe")
	if !method.IsStreamingServer() || method.IsStreamingClient() {
		t.Error("Subscribe is not a stream of the server")
	}
}

// Before v0.6.0 the event of each version had the fields 1 to 3 of the shared
// Event. The engine stored it as bytes, so the same bytes must give the shared
// fields and the body.
func TestEvent_storedBytes(t *testing.T) {
	t.Parallel()

	for name, body := range map[string]proto.Message{
		"1.6": &events16.Event{Body: &events16.Event_Connected{
			Connected: new(events16.Connected),
		}},
		"2.0.1": &events201.Event{Body: &events201.Event_Connected{
			Connected: new(events201.Connected),
		}},
		"2.1": &events21.Event{Body: &events21.Event_Connected{
			Connected: new(events21.Connected),
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkStored(t, body)
		})
	}
}

// stored returns the bytes of an event as the engine stored them before.
func stored(t *testing.T, body proto.Message) []byte {
	t.Helper()

	after, err := proto.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}

	var text []byte

	for number, value := range []string{eventID, stationID} {
		text = protowire.AppendTag(
			text, protowire.Number(number+firstField), protowire.BytesType,
		)
		text = protowire.AppendString(text, value)
	}

	return append(text, after...)
}

// checkStored reads the stored bytes as both events.
func checkStored(t *testing.T, body proto.Message) {
	t.Helper()

	text := stored(t, body)
	shared := new(events.Event)

	err := proto.Unmarshal(text, shared)
	if err != nil {
		t.Fatal(err)
	}

	if shared.GetEventId() != eventID || shared.GetStationId() != stationID {
		t.Errorf("shared fields = %v", shared)
	}

	got := body.ProtoReflect().New().Interface()

	err = proto.Unmarshal(text, got)
	if err != nil {
		t.Fatal(err)
	}

	got.ProtoReflect().SetUnknown(nil)

	if !proto.Equal(got, body) {
		t.Errorf("body = %v, want %v", got, body)
	}
}

// The shared Event never uses a field number of the event of a version.
func TestEvent_fieldNumbers(t *testing.T) {
	t.Parallel()

	shared := new(events.Event).ProtoReflect().Descriptor().Fields()

	for _, version := range []protoreflect.ProtoMessage{
		new(events16.Event), new(events201.Event), new(events21.Event),
	} {
		descriptor := version.ProtoReflect().Descriptor()

		for index := range shared.Len() {
			number := shared.Get(index).Number()
			if descriptor.Fields().ByNumber(number) != nil {
				t.Errorf("%s uses field %d of the shared Event",
					descriptor.FullName(), number)
			}
		}
	}
}
