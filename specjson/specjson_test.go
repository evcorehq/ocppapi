//go:build !functional && !integration

package specjson_test

import (
	"bytes"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/evcorehq/ocppapi/admin"
	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/data"
	"github.com/evcorehq/ocppapi/events"
	events16 "github.com/evcorehq/ocppapi/ocpp16/events"
	"github.com/evcorehq/ocppapi/ocpp21/types"
	"github.com/evcorehq/ocppapi/specjson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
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
		"UNSPECIFIED": {
			new(command.ResetRequest),
			`{"type":"RESET_ENUM_TYPE_UNSPECIFIED"}`, "type",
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
		"required number left out, in an object": {
			new(command.ChangeAvailabilityRequest),
			`{"evse":{},"operationalStatus":"Operative"}`, "evse.id",
		},
		"negative number without a sign": {
			new(events16.Event),
			`{"disconnected":{"code":-1,"reason":""}}`, "disconnected.code",
		},
		"number above uint32": {
			new(events16.Event),
			`{"disconnected":{"code":4294967296.0,"reason":""}}`,
			"disconnected.code",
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
		"dateTime with a comma": {
			new(command.AFRRSignalRequest),
			`{"signal":1,"timestamp":"2026-12-29T10:00:00,5Z"}`, "timestamp",
		},
		"dateTime before the year 1": {
			new(command.AFRRSignalRequest),
			`{"signal":1,"timestamp":"0001-01-01T00:00:00+01:00"}`,
			"timestamp",
		},
		"dateTime after the year 9999": {
			new(command.AFRRSignalRequest),
			`{"signal":1,"timestamp":"9999-12-31T23:59:59-01:00"}`,
			"timestamp",
		},
		"not UTF-8": {
			new(command.DataTransferRequest),
			`{"vendorId":"v","data":"` + "\xff" + `"}`, "",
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

// JSON Schema draft 6 says that a number with no fraction is an integer,
// however it is written.
func TestUnmarshal_integer(t *testing.T) {
	t.Parallel()

	const hundred = 100

	for text, want := range map[string]int32{
		"100": hundred, "100.0": hundred, "1e2": hundred, "1.0E2": hundred,
		"2147483647.0": math.MaxInt32,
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

// The station id comes from the path of a REST request, so a body without it is
// complete.
func TestUnmarshal_stationID(t *testing.T) {
	t.Parallel()

	err := specjson.Unmarshal([]byte(`{}`), new(command.ClearCacheRequest))
	if err != nil {
		t.Error(err)
	}
}

// RFC 3339 allows a small t and z (section 5.6), and an offset.
func TestUnmarshal_dateTime(t *testing.T) {
	t.Parallel()

	const want = 1798538400

	for _, text := range []string{
		"2026-12-29T10:00:00Z", "2026-12-29t10:00:00z",
		"2026-12-29T11:00:00+01:00",
	} {
		request := new(command.AFRRSignalRequest)

		err := specjson.Unmarshal(
			[]byte(`{"signal":1,"timestamp":"`+text+`"}`), request,
		)
		if err != nil || request.GetTimestamp().GetSeconds() != want {
			t.Errorf("%s: got %v, %v", text, request.GetTimestamp(), err)
		}
	}
}

// Unmarshal clears the message first, also when it then finds an error.
func TestUnmarshal_clears(t *testing.T) {
	t.Parallel()

	for _, text := range []string{`{"type":"OnIdle"}`, `[]`} {
		request := new(command.ResetRequest)
		request.StationId = "CS001"

		_ = specjson.Unmarshal([]byte(text), request)
		if request.GetStationId() != "" {
			t.Errorf("%s: stationId stays", text)
		}
	}
}

// Marshal writes no JSON that the spec does not allow.
//
//nolint:exhaustruct_v5 // each message has the wrong field only
func TestMarshal_refuses(t *testing.T) {
	t.Parallel()

	const (
		unknown  = 99
		tooLate  = 253402300800
		noNumber = "NaN"
		aByte    = "\xff"
		aBoolean = "true"
	)

	limit := func(text string) proto.Message {
		return &types.ChargingSchedulePeriodType{Limit: &text}
	}

	for name, entry := range map[string]struct {
		message proto.Message
		field   string
	}{
		"text for a decimal":    {limit(`"16"`), "limit"},
		"boolean for a decimal": {limit(aBoolean), "limit"},
		"null for a decimal":    {limit("null"), "limit"},
		"no number":             {limit(noNumber), "limit"},
		"no text":               {limit(""), "limit"},
		"no JSON": {
			&command.ClearCacheRequest{CustomData: new("{")}, "customData",
		},
		"JSON that is not UTF-8": {
			&command.ClearCacheRequest{CustomData: new(`"` + aByte + `"`)},
			"customData",
		},
		"number that is no value": {
			&command.ResetRequest{Type: unknown}, "type",
		},
		"UNSPECIFIED in a list": {
			&command.GetInstalledCertificateIdsRequest{
				CertificateType: make([]types.GetCertificateIdUseEnumType, 1),
			},
			"certificateType[0]",
		},
		"dateTime after the year 9999": {
			&command.AFRRSignalRequest{
				Timestamp: &timestamppb.Timestamp{Seconds: tooLate},
			},
			"timestamp",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			text, err := specjson.Marshal(entry.message)

			fault, ok := errors.AsType[*specjson.Error](err)
			if !ok || fault.Field != entry.field {
				t.Errorf("got %s, %v, want an error of %s",
					text, err, entry.field)
			}
		})
	}
}

// The Administration API is not of the spec: its JSON is that of Protocol
// Buffers. A field without a value is left out, as in the other APIs.
func TestAdministration(t *testing.T) {
	t.Parallel()

	const text = `{"station":{"stationId":"CS001","securityProfile":2,` +
		`"hasAuthorizationKey":false,"subprotocol":"","connected":false}}`

	response := new(admin.GetStationResponse)

	err := specjson.Unmarshal([]byte(text), response)
	if err != nil {
		t.Fatal(err)
	}

	got, err := specjson.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}

	// protojson puts a space at random places.
	if strings.ReplaceAll(string(got), " ", "") != text {
		t.Errorf("got  %s\nwant %s", got, text)
	}

	err = specjson.Unmarshal([]byte(`{"evse":1}`), response)
	if err == nil {
		t.Error("no error for an unknown field")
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

// checkMarshal checks that a message that Unmarshal gives survives Marshal and
// Unmarshal.
func checkMarshal(t *testing.T, message proto.Message, text []byte) {
	t.Helper()

	if specjson.Unmarshal(text, message) != nil {
		return
	}

	written, err := specjson.Marshal(message)
	if err != nil {
		t.Fatalf("Marshal after Unmarshal: %v", err)
	}

	again := message.ProtoReflect().New().Interface()

	err = specjson.Unmarshal(written, again)
	if err != nil {
		t.Fatalf("Unmarshal of %s: %v", written, err)
	}

	second, err := specjson.Marshal(again)
	if err != nil || !bytes.Equal(written, second) {
		t.Errorf("got %s, %v, want %s", second, err, written)
	}
}
