//go:build !unit && !integration

package ocpp16_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocppapi/internal/testutil"
	"github.com/evcorehq/ocppapi/ocpp16/data"
	"github.com/evcorehq/ocppapi/ocpp16/decider"
	"github.com/evcorehq/ocppapi/ocpp16/events"
	"google.golang.org/protobuf/reflect/protoreflect"
)

const (
	// The names that several tests share.
	stationID        = "stationId"
	status           = "status"
	idTagInfo        = "idTagInfo"
	transactionID    = "transactionId"
	authorize        = "Authorize"
	bootNotification = "BootNotification"
	dataTransfer     = "DataTransfer"
	startTransaction = "StartTransaction"
	stopTransaction  = "StopTransaction"
	signCertificate  = "SignCertificate"
)

// The Decider API asks the CSMS for the business answers of the Charge
// Point operations that need one (OCPP 1.6, chapter 4).
func TestDeciderService_operations(t *testing.T) {
	t.Parallel()

	got := testutil.MethodNames(t,
		decider.File_ocppapi_ocpp16_decider_v1_decider_proto)
	want := []string{
		bootNotification,
		authorize,
		startTransaction,
		stopTransaction,
		dataTransfer,
		signCertificate,
	}

	if !slices.Equal(got, want) {
		t.Errorf("DeciderService = %v, want %v", got, want)
	}
}

// Every request of the Decider API names the Charge Point in field 1,
// station_id (OCPP-J 1.6, section 3.1.1).
func TestRequests_stationID(t *testing.T) {
	t.Parallel()

	testutil.CheckStationID(t,
		decider.File_ocppapi_ocpp16_decider_v1_decider_proto)
}

// compare compares a message with its schema: the one of the request for
// "Name", and of the answer for "NameResponse". differ are the fields that only
// the API has, or only the spec.
func compare(
	t *testing.T, name string, message protoreflect.MessageDescriptor,
	differ ...string,
) {
	t.Helper()

	testutil.CheckMessage(t, "../internal/schemas/ocpp16/"+name+".json",
		message, nil, differ...)
}

// Each event has the fields of its request. Some have the answer of the CSMS
// too.
func TestEvent_schemas(t *testing.T) {
	t.Parallel()

	answers := map[string][]string{
		bootNotification: {status, "interval"},
		dataTransfer:     {status, "responseData"},
		startTransaction: {transactionID, idTagInfo},
		stopTransaction:  {idTagInfo},
	}

	fields := bodies()
	for index := range fields.Len() {
		message := fields.Get(index).Message()
		name := string(message.Name())

		if !slices.Contains(connectionEvents(), name) {
			compare(t, name, message, answers[name]...)
		}
	}
}

// The answer fields of an event have the types of the answer in the Decider
// API, whose schemas other tests check.
func TestEvent_answerTypes(t *testing.T) {
	t.Parallel()

	methods := testutil.Methods(t,
		decider.File_ocppapi_ocpp16_decider_v1_decider_proto)
	for index := range methods.Len() {
		method := methods.Get(index)

		body := bodyOf(method.Name())
		if body != nil {
			checkAnswerTypes(t, body, method.Output())
		}
	}

	transaction := new(events.StartTransaction).ProtoReflect().Descriptor().
		Fields().ByJSONName(transactionID)
	if transaction.Kind() != protoreflect.Int32Kind {
		t.Errorf("transactionId is a %s", transaction.Kind())
	}
}

// checkAnswerTypes checks that the event has each field of the answer.
func checkAnswerTypes(
	t *testing.T, body, answer protoreflect.MessageDescriptor,
) {
	t.Helper()

	for index := range answer.Fields().Len() {
		want := answer.Fields().Get(index)
		got := body.Fields().ByName(answerName(body.Name(), want.Name()))

		if got == nil || got.Kind() != want.Kind() ||
			got.IsList() != want.IsList() ||
			got.Enum() != want.Enum() || got.Message() != want.Message() {
			t.Errorf("%s has no %s as in the answer", body.Name(), want.Name())
		}
	}
}

// bodies returns the fields of Event that hold what it tells of.
//
//nolint:ireturn // protoreflect descriptors are interfaces
func bodies() protoreflect.FieldDescriptors {
	return new(events.Event).ProtoReflect().Descriptor().Oneofs().
		ByName("body").Fields()
}

// bodyOf returns the event of the message. Authorize and SignCertificate have
// none.
//
//nolint:ireturn // protoreflect descriptors are interfaces
func bodyOf(message protoreflect.Name) protoreflect.MessageDescriptor {
	fields := bodies()
	for index := range fields.Len() {
		if body := fields.Get(index).Message(); body.Name() == message {
			return body
		}
	}

	return nil
}

// answerName returns the name of an answer field in the event. The request of
// DataTransfer has data too.
func answerName(message, field protoreflect.Name) protoreflect.Name {
	if message == dataTransfer && field == "data" {
		return "response_data"
	}

	return field
}

// Each call of the Decider API has the fields of its request, and returns the
// ones of the answer. The engine adds the time and the transaction id.
func TestDeciderService_schemas(t *testing.T) {
	t.Parallel()

	ofTheEngine := map[string][]string{
		bootNotification: {"currentTime"},
		startTransaction: {transactionID},
	}

	methods := testutil.Methods(t,
		decider.File_ocppapi_ocpp16_decider_v1_decider_proto)
	for index := range methods.Len() {
		method := methods.Get(index)
		name := string(method.Name())

		compare(t, name, method.Input(), stationID)
		compare(t, name+"Response", method.Output(), ofTheEngine[name]...)
	}
}

// The Data API gives the requests as the Charge Point sent them. A Transaction
// has the id itself.
func TestDataService_schemas(t *testing.T) {
	t.Parallel()

	compare(t, bootNotification,
		new(data.BootNotification).ProtoReflect().Descriptor())
	compare(t, stopTransaction,
		new(data.StopTransaction).ProtoReflect().Descriptor(), transactionID)
}

// connectionEvents are the bodies of Event that are no message of the Charge
// Point.
func connectionEvents() []string {
	return []string{"Connected", "Disconnected", "CallRefused"}
}

// Each message of the Charge Point that the CSMS learns about is one body of
// Event, named as the spec names the message. The other bodies tell of the
// connection and of a refused CALL.
func TestEvent_bodies(t *testing.T) {
	t.Parallel()

	fields := bodies()
	got := make([]string, fields.Len())

	for i := range got {
		got[i] = string(fields.Get(i).Message().Name())

		name := strings.ReplaceAll(string(fields.Get(i).Name()), "_", "")
		if !strings.EqualFold(name, got[i]) {
			t.Errorf("%s holds a %s", name, got[i])
		}
	}

	want := slices.Concat(connectionEvents(), []string{
		bootNotification, "StatusNotification", startTransaction,
		"MeterValues", stopTransaction, dataTransfer,
		"DiagnosticsStatusNotification", "FirmwareStatusNotification",
		"SecurityEventNotification", "LogStatusNotification",
		"SignedFirmwareStatusNotification",
	})

	slices.Sort(got)
	slices.Sort(want)

	if !slices.Equal(got, want) {
		t.Errorf("Event bodies = %v, want %v", got, want)
	}
}
