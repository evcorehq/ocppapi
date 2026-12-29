//go:build !functional && !integration

package specjson_test

import (
	"errors"
	"math"
	"testing"

	"github.com/evcorehq/ocppapi/admin"
	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/data"
	"github.com/evcorehq/ocppapi/events"
	events16 "github.com/evcorehq/ocppapi/ocpp16/events"
	"github.com/evcorehq/ocppapi/specjson"
	"google.golang.org/protobuf/proto"
)

// roundTrips are messages in the form of the spec, one for each way a value is
// written.
func roundTrips() map[string]struct {
	message proto.Message
	text    string
} {
	return map[string]struct {
		message proto.Message
		text    string
	}{
		"enumeration": {
			message: new(command.ResetRequest),
			text:    `{"stationId":"CS001","type":"OnIdle"}`,
		},
		"required number that is zero": {
			message: new(command.CancelReservationRequest),
			text:    `{"reservationId":0,"stationId":"CS001"}`,
		},
		"decimal, dateTime and nested lists": {
			message: new(command.GetCompositeScheduleResponse),
			text: `{"schedule":{"chargingRateUnit":"A",` +
				`"chargingSchedulePeriod":[{"limit":16.50,` +
				`"limit_L2":0.1,"startPeriod":0}],` +
				`"scheduleStart":"2026-12-29T10:00:00.5Z"},` +
				`"status":"Accepted"}`,
		},
		"JSON value": {
			message: new(command.DataTransferRequest),
			text: `{"customData":{"vendorId":"com.example"},` +
				`"data":[1,"<a>",null],"stationId":"CS001","vendorId":"v"}`,
		},
		"list of texts and boolean": {
			message: new(command.GetConfigurationResponse),
			text: `{"configurationKey":[{"key":"HeartbeatInterval",` +
				`"readonly":false,"value":"300"}],"unknownKey":["a","b"]}`,
		},
		"OCPP 1.6 values": {
			message: new(events.Event),
			text: `{"eventId":"7","ocpp16":{"meterValues":{"connectorId":1,` +
				`"meterValue":[{"sampledValue":[{"context":"Sample.Periodic",` +
				`"measurand":"Energy.Active.Import.Register","phase":"L1-N",` +
				`"unit":"Wh","value":"12"}],` +
				`"timestamp":"2026-12-29T10:00:00Z"}]}},"stationId":"CS001"}`,
		},
		"unsigned number": {
			message: new(events16.Event),
			text:    `{"disconnected":{"code":1006,"reason":""}}`,
		},
		"empty page": {
			message: new(data.ListTransactionsResponse),
			text:    `{"nextPageToken":"","transactions":[]}`,
		},
	}
}

func TestRoundTrip(t *testing.T) {
	t.Parallel()

	for name, entry := range roundTrips() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkRoundTrip(t, entry.message, entry.text)
		})
	}
}

func checkRoundTrip(t *testing.T, message proto.Message, text string) {
	t.Helper()

	err := specjson.Unmarshal([]byte(text), message)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	got, err := specjson.Marshal(message)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	if string(got) != text {
		t.Errorf("got  %s\nwant %s", got, text)
	}
}

//nolint:funlen // one entry for each rule
func TestUnmarshal_refuses(t *testing.T) {
	t.Parallel()

	for name, entry := range map[string]struct {
		message proto.Message
		text    string
		field   string
	}{
		"unknown field": {
			new(command.ResetRequest), `{"type":"OnIdle","evse":1}`, "evse",
		},
		"name of the proto": {
			new(command.ResetRequest),
			`{"type":"OnIdle","evse_id":1}`, "evse_id",
		},
		"proto name of a value": {
			new(command.ResetRequest),
			`{"type":"RESET_ENUM_TYPE_ON_IDLE"}`, "type",
		},
		"case of a value": {
			new(command.ResetRequest), `{"type":"onIdle"}`, "type",
		},
		"required number left out": {
			new(command.UnlockConnectorRequest),
			`{"evseId":1}`, "connectorId",
		},
		"text for a number": {
			new(command.UnlockConnectorRequest),
			`{"evseId":"1","connectorId":1}`, "evseId",
		},
		"null": {
			new(command.UnlockConnectorRequest),
			`{"evseId":null,"connectorId":1}`, "evseId",
		},
		"text for a decimal, in a list": {
			new(command.SetChargingProfileRequest),
			`{"evseId":1,"chargingProfile":{"id":1,"stackLevel":0,` +
				`"chargingProfilePurpose":"TxProfile",` +
				`"chargingProfileKind":"Relative","chargingSchedule":[` +
				`{"id":1,"chargingRateUnit":"A","chargingSchedulePeriod":[` +
				`{"startPeriod":0,"limit":"16"}]}]}}`,
			"chargingProfile.chargingSchedule[0]." +
				"chargingSchedulePeriod[0].limit",
		},
		"not a dateTime": {
			new(command.ReserveNowRequest),
			`{"id":1,"expiryDateTime":"tomorrow","idToken":` +
				`{"idToken":"A","type":"Central"}}`, "expiryDateTime",
		},
		"not a list": {
			new(command.GetVariablesRequest),
			`{"getVariableData":{}}`, "getVariableData",
		},
		"data after the object": {
			new(command.ClearCacheRequest), `{} {}`, "",
		},
		"not an object": {
			new(command.ClearCacheRequest), `[]`, "",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkRefused(t, entry.message, entry.text, entry.field)
		})
	}
}

func checkRefused(
	t *testing.T, message proto.Message, text, field string,
) {
	t.Helper()

	err := specjson.Unmarshal([]byte(text), message)

	fault, ok := errors.AsType[*specjson.Error](err)
	if !ok {
		t.Fatalf("got %v, want a *specjson.Error", err)
	}

	if fault.Field != field {
		t.Errorf("field %q, want %q (%v)", fault.Field, field, err)
	}
}

// The station id comes from the path of a REST request, so a body without it is
// complete.
// JSON Schema draft 6 says that a number with no fraction is an integer,
// however it is written.
func TestUnmarshal_integer(t *testing.T) {
	t.Parallel()

	const hundred = 100

	for text, want := range map[string]int32{
		"100": hundred, "100.0": hundred, "1e2": hundred, "1.0E2": hundred,
		"-0.0": 0, "2147483647.0": math.MaxInt32,
	} {
		request := new(command.CancelReservationRequest)

		err := specjson.Unmarshal([]byte(`{"reservationId":`+text+`}`), request)
		if err != nil || request.GetReservationId() != want {
			t.Errorf("%s: %d, %v; want %d",
				text, request.GetReservationId(), err, want)
		}
	}

	for _, text := range []string{
		"100.5", "1e-1", "2147483648.0", "1e999", `"100.0"`,
	} {
		err := specjson.Unmarshal(
			[]byte(`{"reservationId":`+text+`}`),
			new(command.CancelReservationRequest),
		)
		if err == nil {
			t.Errorf("%s: no error", text)
		}
	}
}

func TestUnmarshal_stationID(t *testing.T) {
	t.Parallel()

	err := specjson.Unmarshal([]byte(`{}`), new(command.ClearCacheRequest))
	if err != nil {
		t.Error(err)
	}
}

// The Administration API is not of the spec: its JSON is that of Protocol
// Buffers.
func TestAdministration(t *testing.T) {
	t.Parallel()

	request := new(admin.CreateStationRequest)

	err := specjson.Unmarshal(
		[]byte(`{"stationId":"CS001","securityProfile":2}`), request,
	)
	if err != nil {
		t.Fatal(err)
	}

	if request.GetStationId() != "CS001" {
		t.Errorf("stationId %q", request.GetStationId())
	}

	_, err = specjson.Marshal(request)
	if err != nil {
		t.Error(err)
	}
}

func FuzzUnmarshal(f *testing.F) {
	for _, entry := range roundTrips() {
		f.Add([]byte(entry.text))
	}

	f.Fuzz(func(t *testing.T, text []byte) {
		for _, message := range []proto.Message{
			new(command.SetChargingProfileRequest),
			new(command.DataTransferRequest),
			new(events.Event),
		} {
			checkMarshal(t, message, text)
		}
	})
}

// checkMarshal checks that Marshal takes every message that Unmarshal gives.
func checkMarshal(t *testing.T, message proto.Message, text []byte) {
	t.Helper()

	if specjson.Unmarshal(text, message) != nil {
		return
	}

	_, err := specjson.Marshal(message)
	if err != nil {
		t.Errorf("Marshal after Unmarshal: %v", err)
	}
}
