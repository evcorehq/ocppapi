//go:build !functional && !integration

package specjson_test

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/ocppapi/admin"
	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/data"
	"github.com/evcorehq/ocppapi/events"
	events16 "github.com/evcorehq/ocppapi/ocpp16/events"
	"github.com/evcorehq/ocppapi/ocpp21/messages"
	"github.com/evcorehq/ocppapi/ocpp21/types"
	"github.com/evcorehq/ocppapi/specjson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// The fields that the tests share.
const (
	typeField = "type"
	timestamp = "timestamp"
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

//nolint:funlen,revive // one entry for each rule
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
			`{"type":"RESET_ENUM_TYPE_UNSPECIFIED"}`, typeField,
		},
		"proto name of a value": {
			new(command.ResetRequest),
			`{"type":"RESET_ENUM_TYPE_ON_IDLE"}`, typeField,
		},
		"case of a value": {
			new(command.ResetRequest), `{"type":"onIdle"}`, typeField,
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
		"null for an object": {
			new(command.ChangeAvailabilityRequest),
			`{"evse":null,"operationalStatus":"Operative"}`, "evse",
		},
		"empty list": {
			new(command.ClearTariffsRequest), `{"tariffIds":[]}`, "tariffIds",
		},
		"empty list in an object": {
			new(command.SetChargingProfileRequest),
			`{"evseId":1,"chargingProfile":{"id":1,"stackLevel":0,` +
				`"chargingSchedule":[]}}`,
			"chargingProfile.chargingSchedule",
		},
		"field given twice": {
			new(command.ResetRequest),
			`{"type":"OnIdle","type":"Immediate"}`, typeField,
		},
		"field given twice, in a JSON value": {
			new(command.DataTransferRequest),
			`{"vendorId":"v","data":[1,{"a":{},"b":[{"c":1}],"a":2}]}`,
			"data[1].a",
		},
		"field given twice, after a list": {
			new(command.DataTransferRequest),
			`{"vendorId":"v","data":{"b":[[1,2],{}],"c":{"b":1,"d":2,` +
				`"d":[]}}}`, "data.c.d",
		},
		"two members of a oneof": {
			new(events.Event),
			`{"stationId":"CS001","ocpp16":{},"ocpp21":{}}`, "ocpp21",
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
		"not UTF-8": {
			new(command.DataTransferRequest),
			`{"vendorId":"v","data":"` + "\xff" + `"}`, "",
		},
		"not a list": {
			new(command.GetVariablesRequest),
			`{"getVariableData":{}}`, "getVariableData",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkRefused(t, entry.message, entry.text, entry.field)
		})
	}
}

// The text must be one JSON object.
func TestUnmarshal_refusesText(t *testing.T) {
	t.Parallel()

	for _, text := range []string{"", "[]", "1", "{} {}"} {
		checkRefused(t, new(command.ClearCacheRequest), text, "")
	}
}

// A surrogate is a character only as a pair (RFC 8259, section 8.2). The
// decoder of Go replaces a single one in silence.
func TestUnmarshal_surrogates(t *testing.T) {
	t.Parallel()

	vendor := func(text string) (string, error) {
		request := new(command.DataTransferRequest)
		err := specjson.Unmarshal(
			fmt.Appendf(nil, `{"vendorId":"%s"}`, text), request,
		)

		return request.GetVendorId(), err
	}

	for text, want := range map[string]string{
		`\uD800\uDC00`: "\U00010000", `\udbff\udfff`: "\U0010FFFF",
		`\uD7FF`: "\uD7FF", `\uE000`: "\uE000",
		`\uD83D\uDE97`: "\U0001F697", `\\uD83D`: `\uD83D`, `\u0041`: "A",
	} {
		got, err := vendor(text)
		if err != nil || got != want {
			t.Errorf("%s: got %q, %v, want %q", text, got, err, want)
		}
	}

	for _, text := range []string{
		`\uD800`, `\uDBFF`, `\uDC00`, `\uDFFF`, `\uD7FF\uDC00`,
		`\uD800\uE000`, `\uD800\uDBFF`,
		`\uD83D`, `\uDE97`, `\uD83D\u0041`, `\uD83Dabcdef`, `\uDE97\uD83D`,
	} {
		got, err := vendor(text)
		if err == nil {
			t.Errorf("%s: got %q and no error", text, got)
		}
	}
}

// The lists of GetConfiguration can be empty (OCPP 1.6, section 5.8).
func TestUnmarshal_emptyList(t *testing.T) {
	t.Parallel()

	for text, message := range map[string]proto.Message{
		`{"key":[]}`: new(command.GetConfigurationRequest),
		`{"configurationKey":[],"unknownKey":[]}`: new(
			command.GetConfigurationResponse,
		),
	} {
		err := specjson.Unmarshal([]byte(text), message)
		if err != nil {
			t.Errorf("%s: %v", text, err)
		}
	}
}

// timed returns an AFRRSignalRequest with the dateTime.
func timed(moment string) string {
	return `{"signal":1,"timestamp":"` + moment + `"}`
}

// A dateTime is that of RFC 3339, in the years 1 to 9999.
func TestUnmarshal_refusesDateTime(t *testing.T) {
	t.Parallel()

	for name, text := range map[string]string{
		"no dateTime":         "tomorrow",
		"a comma":             "2026-12-29T10:00:00,5Z",
		"before the year 1":   "0001-01-01T00:00:00+01:00",
		"after the year 9999": "9999-12-31T23:59:59-01:00",
		"an offset of a day":  "2026-12-29T10:00:00+24:00",
		"an offset minute 60": "2026-12-29T10:00:00+01:60",
		"an hour of a digit":  "2026-12-29T1:00:00Z",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkRefused(t, new(command.AFRRSignalRequest),
				timed(text), timestamp)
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

	const none, hundred = 0, 100

	for text, want := range map[string]int32{
		"100": hundred, "100.0": hundred, "1e2": hundred, "1.0E2": hundred,
		"2147483647.0": math.MaxInt32, "0.01e4": hundred, "1000e-1": hundred,
		"0.0": none, "-0.0": none, "0e999999999999999999999": none,
		"-1.0e2": -hundred,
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
		"0.9999999999999999999999", "100.00000000000000000001",
		"1e999999999999999999999", "1e-999999999999999999999",
		"1e999999999",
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
			[]byte(timed(text)), request,
		)
		if err != nil || request.GetTimestamp().GetSeconds() != want {
			t.Errorf("%s: got %v, %v", text, request.GetTimestamp(), err)
		}
	}
}

// RFC 3339 allows second 60 for a leap second (section 5.7). A station may send
// it, and a Timestamp has no such second. A caller must be exact.
func TestUnmarshal_leapSecond(t *testing.T) {
	t.Parallel()

	const nextYear = "2017-01-01T00:00:00Z"

	for text, isDateTime := range map[string]bool{
		"2016-12-31T23:59:60Z":      true,
		"2016-12-31T23:59:60.9Z":    true,
		"2017-01-01T00:59:60+01:00": true,
		"2016-12-31T23:60:00Z":      false,
		"2016-12-31T23:59:61Z":      false,
		"2016-12-30T23:59:60Z":      false,
		"2017-01-01T24:59:60Z":      false,
	} {
		event := new(messages.TransactionEventRequest)

		err := specjson.Unmarshal([]byte(
			`{"eventType":"Started","timestamp":"`+text+`",`+
				`"triggerReason":"CablePluggedIn","seqNo":0,`+
				`"transactionInfo":{"transactionId":"T1"}}`,
		), event)
		if (err == nil) != isDateTime || isDateTime &&
			event.GetTimestamp().AsTime().Format(time.RFC3339Nano) !=
				nextYear {
			t.Errorf("%s: got %v, %v", text, event.GetTimestamp(), err)
		}
	}

	checkRefused(t, new(command.AFRRSignalRequest),
		timed("2016-12-31T23:59:60Z"), timestamp)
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

// A decimal is a number in JSON.
func TestMarshal_refusesDecimal(t *testing.T) {
	t.Parallel()

	for _, text := range []string{"", "null", "true", `"16"`, "NaN", "1,5"} {
		period := new(types.ChargingSchedulePeriodType)
		period.Limit = &text

		_, err := specjson.Marshal(period)

		fault, ok := errors.AsType[*specjson.Error](err)
		if !ok || fault.Field != "limit" {
			t.Errorf("%q: got %v, want an error of limit", text, err)
		}
	}
}

// The engine empties the numbers of an event when it removes a station. The
// event then has no value for a decimal that the spec requires, and its other
// fields still have to reach the reader.
func TestMarshal_emptyRequiredDecimal(t *testing.T) {
	t.Parallel()

	//nolint:exhaustruct_v5 // the decimal has no value
	text, err := specjson.Marshal(&types.SampledValueType{
		Context: types.ReadingContextEnumType_READING_CONTEXT_ENUM_TYPE_TRIGGER,
	})
	if err != nil || string(text) != `{"context":"Trigger"}` {
		t.Errorf("got %s, %v", text, err)
	}
}

// Marshal writes no JSON that the spec does not allow.
//
//nolint:exhaustruct_v5 // each message has the wrong field only
func TestMarshal_refuses(t *testing.T) {
	t.Parallel()

	const (
		unknown = 99
		tooLate = 253402300800
		aByte   = "\xff"
		oneItem = 1
	)

	for name, entry := range map[string]struct {
		message proto.Message
		field   string
	}{
		"no JSON": {
			&command.ClearCacheRequest{CustomData: new("{")}, "customData",
		},
		"JSON that is not UTF-8": {
			&command.ClearCacheRequest{CustomData: new(`"` + aByte + `"`)},
			"customData",
		},
		"number that is no value": {
			&command.ResetRequest{Type: unknown}, typeField,
		},
		"UNSPECIFIED in a list": {
			&command.GetInstalledCertificateIdsRequest{
				CertificateType: make(
					[]types.GetCertificateIdUseEnumType, oneItem,
				),
			},
			"certificateType[0]",
		},
		"dateTime after the year 9999": {
			&command.AFRRSignalRequest{
				Timestamp: &timestamppb.Timestamp{Seconds: tooLate},
			},
			timestamp,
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
// Unmarshal, and that the error of Unmarshal is an *Error.
func checkMarshal(t *testing.T, message proto.Message, text []byte) {
	t.Helper()

	err := specjson.Unmarshal(text, message)
	if err != nil {
		_, isError := errors.AsType[*specjson.Error](err)
		if !isError {
			t.Errorf("%q: got %T, want *specjson.Error", text, err)
		}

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

// The path of a field deep in a text does not take much more memory than the
// text. The test does not run in parallel, because it reads the memory that the
// whole program takes.
//
//nolint:paralleltest // see above
func TestUnmarshal_deepPath(t *testing.T) {
	const (
		depth  = 4000
		length = 100
		limit  = 32 << 20
	)

	name := strings.Repeat("n", length)
	text := `{"vendorId":"v","data":` +
		strings.Repeat(`{"`+name+`":`, depth) + `{"a":1,"a":2}` +
		strings.Repeat("}", depth) + "}"

	var before, after runtime.MemStats

	runtime.ReadMemStats(&before)

	err := specjson.Unmarshal([]byte(text), new(command.DataTransferRequest))

	runtime.ReadMemStats(&after)

	var wrong *specjson.Error
	if !errors.As(err, &wrong) ||
		wrong.Field != "data."+strings.Repeat(name+".", depth)+"a" {
		t.Errorf("error = %.100v, want the path of the field", err)
	}

	if taken := after.TotalAlloc - before.TotalAlloc; taken > limit {
		t.Errorf("%d bytes taken, want at most %d", taken, limit)
	}
}
