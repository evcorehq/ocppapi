//go:build !unit && !integration

package command_test

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/internal/testutil"
	"google.golang.org/protobuf/reflect/protoreflect"
)

const (
	// The only service of the proto file.
	firstService = 0
	// The folders with the official schemas.
	folder16 = "../internal/schemas/ocpp16/"
	folder21 = "../internal/schemas/ocpp21/"
	// The field that names the station in every request.
	stationIDField protoreflect.FieldNumber = 1
	// The fields that the API adds to a request and to a response.
	stationID = "stationId"
	exchange  = "exchange"
)

// only16 are the commands that OCPP 2.x does not have.
func only16() []string {
	return []string{"ChangeConfiguration", "GetConfiguration", "GetDiagnostics"}
}

// methods returns the RPCs of the service.
//
//nolint:ireturn // protoreflect descriptors are interfaces
func methods() protoreflect.MethodDescriptors {
	return command.File_ocppapi_command_v1_command_proto.
		Services().Get(firstService).Methods()
}

// Each request and response has the fields and the values of its JSON schema in
// OCPP 2.1 (Part 3). The API adds the values of OCPP 1.6 to five enumerations.
func TestCommandService_schemas(t *testing.T) {
	t.Parallel()

	notSupported := []string{"NotSupported"}
	more := map[string][]string{
		"ResetEnumType": {"Soft", "Hard"},
		"MessageTriggerEnumType": {
			"DiagnosticsStatusNotification", "SignedFirmwareStatusNotification",
		},
		"UnlockStatusEnumType":          notSupported,
		"SendLocalListStatusEnumType":   notSupported,
		"ChargingProfileStatusEnumType": notSupported,
	}

	for index := range methods().Len() {
		method := methods().Get(index)
		name := string(method.Name())

		request := folder21 + name + "Request.json"
		if slices.Contains(only16(), name) {
			request = folder16 + name + ".json"
		}

		testutil.CheckMessage(t, request, method.Input(), more, stationID)

		response := folder21 + name + "Response.json"
		if slices.Contains(only16(), name) {
			response = folder16 + name + "Response.json"
		}

		testutil.CheckMessage(t, response, method.Output(), more, exchange)
	}
}

// Every message that the CSMS starts in OCPP 2.1 has an RPC with its name. The
// events of the station and the answers to them are in other APIs.
func TestCommandService_messages(t *testing.T) {
	t.Parallel()

	files, err := os.ReadDir(folder21)
	if err != nil {
		t.Fatal(err)
	}

	var got []string

	for _, file := range files {
		name, isRequest := strings.CutSuffix(file.Name(), "Request.json")
		if isRequest && methods().ByName(protoreflect.Name(name)) == nil {
			got = append(got, name)
		}
	}

	want := []string{
		// The station starts these.
		"Authorize", "BatterySwap", "BootNotification",
		"ClearedChargingLimit", "ClosePeriodicEventStream",
		"FirmwareStatusNotification", "Get15118EVCertificate",
		"GetCertificateStatus", "Heartbeat",
		"LogStatusNotification", "MeterValues", "NotifyChargingLimit",
		"NotifyCustomerInformation", "NotifyDERAlarm", "NotifyDERStartStop",
		"NotifyDisplayMessages", "NotifyEVChargingNeeds",
		"NotifyEVChargingSchedule", "NotifyEvent", "NotifyMonitoringReport",
		"NotifyPriorityCharging", "NotifyReport", "NotifySettlement",
		"OpenPeriodicEventStream", "PublishFirmwareStatusNotification",
		"PullDynamicScheduleUpdate", "ReportChargingProfiles",
		"ReportDERControl", "ReservationStatusUpdate",
		"SecurityEventNotification", "SignCertificate",
		"StatusNotification", "TransactionEvent", "VatNumberValidation",
	}
	if !slices.Equal(got, want) {
		t.Errorf("messages without an RPC = %q, want %q", got, want)
	}
}

// Every request names the station in field 1, station_id (Part 4, section
// 3.1.1), and has the name of its message.
func TestRequests_names(t *testing.T) {
	t.Parallel()

	for index := range methods().Len() {
		method := methods().Get(index)

		field := method.Input().Fields().ByNumber(stationIDField)
		if field == nil || field.JSONName() != stationID ||
			field.Kind() != protoreflect.StringKind {
			t.Errorf("%s: field 1 is not %s", method.Name(), stationID)
		}

		if method.Input().Name() != method.Name()+"Request" ||
			method.Output().Name() != method.Name()+"Response" {
			t.Errorf("%s takes a %s and returns a %s", method.Name(),
				method.Input().Name(), method.Output().Name())
		}
	}
}

// The API tells the CSMS which CALLERROR the station sent (Part 4, Table 7).
func TestCallError_fields(t *testing.T) {
	t.Parallel()

	fields := new(command.CallError).ProtoReflect().Descriptor().Fields()

	got := make([]string, fields.Len())
	for index := range got {
		got[index] = fields.Get(index).JSONName()
	}

	want := []string{"errorCode", "errorDescription", "errorDetails"}
	if !slices.Equal(got, want) {
		t.Errorf("CallError has %v, want %v", got, want)
	}
}
