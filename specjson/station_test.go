//go:build !functional && !integration

package specjson_test

import (
	"testing"
	"time"

	"github.com/evcorehq/ocppapi/events"
	"github.com/evcorehq/ocppapi/ocpp21/messages"
	"github.com/evcorehq/ocppapi/specjson"
	"google.golang.org/protobuf/proto"
)

// A time that a Timestamp cannot hold is the nearest one that it can. One such
// time in an event would end the stream of all stations.
func TestUnmarshal_timeOfStation(t *testing.T) {
	t.Parallel()

	const (
		first = "0001-01-01T00:00:00Z"
		last  = "9999-12-31T23:59:59Z"
	)

	for text, want := range map[string]string{
		"0000-01-01T00:00:00Z":          first,
		"0001-01-01T00:00:00+01:00":     first,
		first:                           first,
		"0001-01-01T00:00:00.5Z":        "0001-01-01T00:00:00.5Z",
		"9999-12-31T23:59:59.999Z":      "9999-12-31T23:59:59.999Z",
		"9999-12-31T23:59:59-01:00":     last,
		"9999-12-31T23:59:59.999-23:59": last,
		"2026-12-29T10:00:00.123+01:00": "2026-12-29T09:00:00.123Z",
	} {
		message := new(messages.HeartbeatResponse)

		err := specjson.Unmarshal([]byte(`{"currentTime":"`+text+`"}`), message)
		if err != nil {
			t.Fatalf("%s: %v", text, err)
		}

		got := message.GetCurrentTime()
		if got.CheckValid() != nil ||
			got.AsTime().Format(time.RFC3339Nano) != want {
			t.Errorf("%s: got %v, want %s", text, got.AsTime(), want)
		}
	}
}

// A client reads what the engine wrote. The events of a station that was
// deleted have no meter values, and a station can send loose JSON.
func TestUnmarshal_messageOfStation(t *testing.T) {
	t.Parallel()

	const vendor = `{"ocpp21":{"dataTransfer":{"request":{"vendorId":`

	for name, entry := range map[string]struct{ text, want string }{
		"no decimal": {
			`{"ocpp21":{"meterValues":{"evseId":1,"meterValue":[{` +
				`"sampledValue":[{}],"timestamp":"2026-12-29T10:00:00Z"}]}}}`,
			`{"ocpp21":{"meterValues":{"evseId":1,"meterValue":[{` +
				`"sampledValue":[{}],"timestamp":"2026-12-29T10:00:00Z"}]}}}`,
		},
		"name given twice": {
			vendor + `"a","vendorId":"b"}}}}`, vendor + `"b"}}}}`,
		},
		"half of a surrogate pair": {
			vendor + `"\ud800"}}}}`, vendor + "\"\ufffd\"}}}}",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkEvent(t, entry.text, entry.want)
		})
	}

	// Protocol Buffers has no text that is not UTF-8.
	checkRefused(t, new(events.Event), "{\"eventId\":\"\xff\"}", "")
}

// checkEvent reads text as an Event and checks the JSON of its body.
func checkEvent(t *testing.T, text, want string) {
	t.Helper()

	event := new(events.Event)

	err := specjson.Unmarshal([]byte(text), event)
	if err != nil {
		t.Fatal(err)
	}

	got, err := specjson.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}

	expected := new(events.Event)

	err = specjson.Unmarshal([]byte(want), expected)
	if err != nil || !proto.Equal(event, expected) {
		t.Errorf("got %s, want %s, %v", got, want, err)
	}
}
