//go:build !functional && !integration

package translate_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/internal/schemas"
	"github.com/evcorehq/ocppapi/specjson"
	"github.com/evcorehq/ocppapi/translate"
	"google.golang.org/protobuf/proto"
)

// actions returns the names of the commands.
func actions() []string {
	methods := command.File_ocppapi_command_v1_command_proto.Services().
		ByName("CommandService").Methods()
	names := make([]string, methods.Len())

	for index := range names {
		names[index] = string(methods.Get(index).Name())
	}

	return names
}

// New gives a CALL that the official schema of the version accepts, or an error
// of a documented kind, for every request that specjson reads.
func FuzzNew(f *testing.F) {
	names := actions()

	for _, entry := range calls16() {
		f.Add(uint(slices.Index(names, entry.message)), []byte(entry.request))
	}

	f.Fuzz(func(t *testing.T, number uint, text []byte) {
		message := newMessage(t, names[number%uint(len(names))]+"Request")
		if specjson.Unmarshal(text, message) != nil {
			return
		}

		for _, version := range []translate.Version{
			translate.OCPP16, translate.OCPP201, translate.OCPP21,
		} {
			checkNew(t, version, message)
		}
	})
}

func checkNew(t *testing.T, version translate.Version, message proto.Message) {
	t.Helper()

	call, err := translate.New(version, message)
	if err != nil {
		_, isField := errors.AsType[*translate.FieldError](err)
		if call != nil || !isField && !errors.Is(err, translate.ErrAction) {
			t.Errorf("OCPP %s, %v: got %v, %v", version, message, call, err)
		}

		return
	}

	err = schemas.CheckRequest(string(version), call.Action, call.Payload)
	if err != nil {
		t.Errorf("OCPP %s: %s %s: %v", version, call.Action, call.Payload, err)
	}
}

// Response refuses a text that is not one JSON object or null. An
// answer that it takes can be written as JSON, and read again without a change.
func FuzzResponse(f *testing.F) {
	entries := answers16()

	for index, entry := range entries {
		f.Add(uint(index), []byte(entry.answer))
	}

	for _, answer := range []string{`null`, `{"status":"Accepted"} {}`} {
		f.Add(uint(len(entries)), []byte(answer))
	}

	f.Fuzz(func(t *testing.T, number uint, answer []byte) {
		// The payload is a part of a WebSocket text message, which is UTF-8
		// (RFC 6455, section 5.6).
		if utf8.Valid(answer) {
			checkResponse(t, entries[number%uint(len(entries))], answer)
		}
	})
}

func checkResponse(t *testing.T, entry answered, answer []byte) {
	t.Helper()

	call, err := translate.New(
		translate.OCPP16, request(t, entry.action, entry.request),
	)
	if err != nil {
		t.Fatal(err)
	}

	response := newMessage(t, entry.action+"Response")
	if call.Response(answer, response) == nil {
		checkAnswerText(t, answer, response)
	}
}

func checkAnswerText(t *testing.T, answer []byte, response proto.Message) {
	t.Helper()

	trimmed := string(bytes.TrimSpace(answer))
	if !json.Valid(answer) ||
		trimmed != "null" && !strings.HasPrefix(trimmed, "{") {
		t.Fatalf("%q: no error, and it is not one JSON object", answer)
	}

	text, err := specjson.Marshal(response)
	if err != nil || !json.Valid(text) {
		t.Fatalf("%s: Marshal gave %s, %v", answer, text, err)
	}

	reflected := response.ProtoReflect()

	err = specjson.Unmarshal(text, reflected.New().Interface())
	if err != nil {
		t.Fatalf("%s: Unmarshal of %s: %v", answer, text, err)
	}

	// The exchange has the spaces of the answer, which Marshal leaves out.
	checkRoundTrip(t, response)
}

// checkRoundTrip checks that Unmarshal reads what Marshal writes, for a
// response without its exchange.
func checkRoundTrip(t *testing.T, response proto.Message) {
	t.Helper()

	reflected := response.ProtoReflect()
	reflected.Clear(reflected.Descriptor().Fields().ByName("exchange"))

	text, err := specjson.Marshal(response)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	again := reflected.New().Interface()

	err = specjson.Unmarshal(text, again)
	if err != nil || !proto.Equal(response, again) {
		t.Errorf("%s: got %v, %v, want %v", text, again, err, response)
	}
}
