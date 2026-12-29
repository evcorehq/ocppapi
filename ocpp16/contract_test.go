//go:build !functional && !integration

package ocpp16_test

import (
	"slices"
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

	bodies := new(events.Event).ProtoReflect().Descriptor().Oneofs().
		ByName("body").Fields()

	for index := range bodies.Len() {
		message := bodies.Get(index).Message()
		name := string(message.Name())

		if !slices.Contains(connectionEvents(), name) {
			compare(t, name, message, answers[name]...)
		}
	}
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

	fields := new(events.Event).ProtoReflect().Descriptor().Oneofs().
		ByName("body").Fields()
	got := make([]string, fields.Len())

	for i := range got {
		got[i] = string(fields.Get(i).Message().Name())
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
