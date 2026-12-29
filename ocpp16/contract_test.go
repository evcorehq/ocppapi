//go:build !functional && !integration

package ocpp16_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocppapi/internal/specoption"
	"github.com/evcorehq/ocppapi/ocpp16/data"
	"github.com/evcorehq/ocppapi/ocpp16/decider"
	"github.com/evcorehq/ocppapi/ocpp16/events"
	"github.com/evcorehq/ocppapi/ocpp16/types"
	"google.golang.org/protobuf/reflect/protoreflect"
)

const (
	// The only service of each proto file.
	firstService = 0
	// The number of services in each proto file.
	serviceCount = 1
	// The number of UNSPECIFIED, the first value of every enumeration.
	unspecified = 0
	// Each enumeration has one value that is not a spec value.
	unspecifiedCount = 1
	// The separator of the words of an upper snake case name.
	underscore = "_"
	// The field that names the Charge Point in every request.
	stationIDField protoreflect.FieldNumber = 1
	// Spec values that several enumerations share.
	accepted = "Accepted"
	rejected = "Rejected"
	idle     = "Idle"
	// Names that several operations or enumerations share.
	stationID          = "stationId"
	statusField        = "status"
	location           = "location"
	idTag              = "idTag"
	requestID          = "requestId"
	retries            = "retries"
	retryInterval      = "retryInterval"
	dataTransfer       = "DataTransfer"
	bootNotification   = "BootNotification"
	firmwareStatus     = "FirmwareStatusNotification"
	statusNotification = "StatusNotification"
	meterValues        = "MeterValues"
)

// methods returns the RPC names of the only service of a proto file.
func methods(t *testing.T, file protoreflect.FileDescriptor) []string {
	t.Helper()

	if file.Services().Len() != serviceCount {
		t.Fatalf("%s: want exactly one service", file.Path())
	}

	list := file.Services().Get(firstService).Methods()
	names := make([]string, list.Len())

	for i := range names {
		names[i] = string(list.Get(i).Name())
	}

	return names
}

// The Decider API asks the CSMS for the business answers of the Charge
// Point operations that need one (OCPP 1.6, chapter 4).
func TestDeciderService_operations(t *testing.T) {
	t.Parallel()

	got := methods(t, decider.File_ocppapi_ocpp16_decider_v1_decider_proto)
	want := []string{
		bootNotification,
		"Authorize",
		"StartTransaction",
		"StopTransaction",
		dataTransfer,
		"SignCertificate",
	}

	if !slices.Equal(got, want) {
		t.Errorf("DeciderService = %v, want %v", got, want)
	}
}

// Every request of the Decider API names the Charge Point in field 1,
// station_id (OCPP-J 1.6, section 3.1.1).
func TestRequests_stationID(t *testing.T) {
	t.Parallel()

	list := decider.File_ocppapi_ocpp16_decider_v1_decider_proto.
		Services().Get(firstService).Methods()
	for i := range list.Len() {
		input := list.Get(i).Input()

		field := input.Fields().ByNumber(stationIDField)
		if field == nil || field.Name() != "station_id" ||
			field.Kind() != protoreflect.StringKind {
			t.Errorf("%s: field 1 is not station_id", input.FullName())
		}
	}
}

// specFields is a message and the spec's field names for it, after the
// station id of a request.
type specFields struct {
	message protoreflect.ProtoMessage
	want    []string
}

// securityFields lists messages of the Security Whitepaper (chapters 5 and 6).
func securityFields() []specFields {
	return []specFields{
		{
			new(decider.SignCertificateRequest),
			[]string{stationID, "csr"},
		},
		{
			new(events.SecurityEventNotification),
			[]string{"type", "timestamp", "techInfo"},
		},
		{
			new(events.SignedFirmwareStatusNotification),
			[]string{statusField, requestID},
		},
	}
}

// dataFields lists messages of package data.
func dataFields() []specFields {
	return []specFields{
		{
			new(data.BootNotification),
			[]string{
				"chargeBoxSerialNumber", "chargePointModel",
				"chargePointSerialNumber", "chargePointVendor",
				"firmwareVersion", "iccid", "imsi", "meterSerialNumber",
				"meterType",
			},
		},
		{
			new(data.StopTransaction),
			[]string{
				idTag, "meterStop", "timestamp", "reason",
				"transactionData",
			},
		},
	}
}

// sharedFields lists messages of packages decider and types.
func sharedFields() []specFields {
	return []specFields{
		{
			new(decider.BootNotificationRequest),
			[]string{
				stationID, "chargeBoxSerialNumber", "chargePointModel",
				"chargePointSerialNumber", "chargePointVendor",
				"firmwareVersion", "iccid", "imsi", "meterSerialNumber",
				"meterType",
			},
		},
		{
			new(types.IdTagInfo),
			[]string{"expiryDate", "parentIdTag", statusField},
		},
		{
			new(types.ChargingProfile),
			[]string{
				"chargingProfileId", "transactionId", "stackLevel",
				"chargingProfilePurpose", "chargingProfileKind",
				"recurrencyKind", "validFrom", "validTo", "chargingSchedule",
			},
		},
		{
			new(types.SampledValue),
			[]string{
				"value", "context", "format", "measurand", "phase",
				location, "unit",
			},
		},
	}
}

// The JSON names are the spec's field names, so the REST API reads like the
// spec (OCPP 1.6, chapters 6 and 7).
func TestJSONNames_spec(t *testing.T) {
	t.Parallel()

	for _, test := range slices.Concat(
		securityFields(), dataFields(), sharedFields(),
	) {
		desc := test.message.ProtoReflect().Descriptor()
		fields := desc.Fields()
		got := make([]string, fields.Len())

		for i := range got {
			got[i] = fields.Get(i).JSONName()
		}

		if !slices.Equal(got, test.want) {
			t.Errorf("%s JSON = %v, want %v", desc.FullName(), got, test.want)
		}
	}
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

	want := []string{
		"Connected", "Disconnected", bootNotification,
		statusNotification, "StartTransaction", meterValues,
		"StopTransaction", dataTransfer, "DiagnosticsStatusNotification",
		firmwareStatus, "SecurityEventNotification",
		"LogStatusNotification", "SignedFirmwareStatusNotification",
		"CallRefused",
	}

	if !slices.Equal(got, want) {
		t.Errorf("Event bodies = %v, want %v", got, want)
	}
}

// upperSnake turns a spec name into upper snake case, for example
// "ConcurrentTx" into "CONCURRENT_TX" and "L1-N" into "L1_N".
func upperSnake(name string) string {
	boundary := regexp.MustCompile(`([a-z0-9])([A-Z])|([A-Z])([A-Z][a-z])`)
	name = strings.NewReplacer(".", underscore, "-", underscore).Replace(name)

	return strings.ToUpper(boundary.ReplaceAllString(name, "${1}${3}_${2}${4}"))
}

// protoValue returns the proto enum value name of a spec value, for example
// "ConcurrentTx" of AuthorizationStatus gives
// AUTHORIZATION_STATUS_CONCURRENT_TX.
func protoValue(enum protoreflect.EnumDescriptor, value string) string {
	// Units and SoC keep their letters together.
	exceptions := map[string]string{
		"SoC": "SOC", "kWh": "KWH", "kW": "KW", "kVA": "KVA",
	}

	name, ok := exceptions[value]
	if !ok {
		name = upperSnake(value)
	}

	return upperSnake(string(enum.Name())) + underscore + name
}

// specEnum is an enumeration and the spec's values for it, in the spec's
// order.
type specEnum struct {
	enum protoreflect.EnumDescriptor
	spec []string
}

// typesEnum returns the named enumeration of package types.
//
//nolint:ireturn // protoreflect descriptors are interfaces.
func typesEnum(name protoreflect.Name) protoreflect.EnumDescriptor {
	return types.File_ocppapi_ocpp16_types_v1_types_proto.Enums().ByName(name)
}

// typesEnums lists the enumerations of package types (OCPP 1.6, chapter 7).
func typesEnums() []specEnum {
	return []specEnum{
		{typesEnum("AuthorizationStatus"), []string{ // 7.2
			accepted, "Blocked", "Expired", "Invalid", "ConcurrentTx",
		}},
		{typesEnum("DataTransferStatus"), []string{ // 7.23
			accepted, rejected, "UnknownMessageId", "UnknownVendorId",
		}},
		{typesEnum("RegistrationStatus"), []string{ // 7.38
			accepted, "Pending", rejected,
		}},
		{typesEnum("Reason"), []string{ // 7.36
			"DeAuthorized", "EmergencyStop", "EVDisconnected", "HardReset",
			"Local", "Other", "PowerLoss", "Reboot", "Remote", "SoftReset",
			"UnlockCommand",
		}},
		{typesEnum("ChargePointErrorCode"), []string{ // 7.6
			"ConnectorLockFailure", "EVCommunicationError", "GroundFailure",
			"HighTemperature", "InternalError", "LocalListConflict",
			"NoError", "OtherError", "OverCurrentFailure", "OverVoltage",
			"PowerMeterFailure", "PowerSwitchFailure", "ReaderFailure",
			"ResetFailure", "UnderVoltage", "WeakSignal",
		}},
		{typesEnum("ChargePointStatus"), []string{ // 7.7
			"Available", "Preparing", "Charging", "SuspendedEVSE",
			"SuspendedEV", "Finishing", "Reserved", "Unavailable", "Faulted",
		}},
		{typesEnum("ChargingProfilePurposeType"), []string{ // 7.10
			"ChargePointMaxProfile", "TxDefaultProfile", "TxProfile",
		}},
		{typesEnum("ChargingProfileKindType"), []string{ // 7.9
			"Absolute", "Recurring", "Relative",
		}},
		{typesEnum("RecurrencyKindType"), []string{ // 7.37
			"Daily", "Weekly",
		}},
		{typesEnum("ChargingRateUnitType"), []string{"W", "A"}}, // 7.12
		{typesEnum("ReadingContext"), []string{ // 7.35
			"Interruption.Begin", "Interruption.End", "Other", "Sample.Clock",
			"Sample.Periodic", "Transaction.Begin", "Transaction.End",
			"Trigger",
		}},
		{typesEnum("ValueFormat"), []string{"Raw", "SignedData"}}, // 7.49
		{typesEnum("Measurand"), []string{ // 7.31
			"Current.Export", "Current.Import", "Current.Offered",
			"Energy.Active.Export.Register", "Energy.Active.Import.Register",
			"Energy.Reactive.Export.Register",
			"Energy.Reactive.Import.Register",
			"Energy.Active.Export.Interval", "Energy.Active.Import.Interval",
			"Energy.Reactive.Export.Interval",
			"Energy.Reactive.Import.Interval", "Frequency",
			"Power.Active.Export", "Power.Active.Import", "Power.Factor",
			"Power.Offered", "Power.Reactive.Export", "Power.Reactive.Import",
			"RPM", "SoC", "Temperature", "Voltage",
		}},
		{typesEnum("Phase"), []string{ // 7.34
			"L1", "L2", "L3", "N", "L1-N", "L2-N", "L3-N", "L1-L2", "L2-L3",
			"L3-L1",
		}},
		{typesEnum("Location"), []string{ // 7.30
			"Body", "Cable", "EV", "Inlet", "Outlet",
		}},
		{typesEnum("UnitOfMeasure"), []string{ // 7.45
			"Wh", "kWh", "varh", "kvarh", "W", "kW", "VA", "kVA", "var",
			"kvar", "A", "V", "Celsius", "Fahrenheit", "K", "Percent",
		}},
	}
}

// securityEnums lists the enumerations of the Security Whitepaper (chapter
// 6).
func securityEnums() []specEnum {
	enums := events.File_ocppapi_ocpp16_events_v1_events_proto.Enums()

	generic := decider.File_ocppapi_ocpp16_decider_v1_decider_proto.Enums().
		ByName("GenericStatusEnumType")

	return []specEnum{
		{generic, []string{accepted, rejected}}, // 6.10
		{enums.ByName("FirmwareStatusEnumType"), []string{ // 6.8
			"Downloaded", "DownloadFailed", "Downloading",
			"DownloadScheduled", "DownloadPaused", idle,
			"InstallationFailed", "Installing", "Installed",
			"InstallRebooting", "InstallScheduled",
			"InstallVerificationFailed", "InvalidSignature",
			"SignatureVerified",
		}},
		{enums.ByName("UploadLogStatusEnumType"), []string{ // 6.19
			"BadMessage", idle, "NotSupportedOperation",
			"PermissionDenied", "Uploaded", "UploadFailure", "Uploading",
		}},
	}
}

// eventsEnums lists the enumerations of package events (OCPP 1.6, chapter 7).
func eventsEnums() []specEnum {
	enums := events.File_ocppapi_ocpp16_events_v1_events_proto.Enums()

	return []specEnum{
		{enums.ByName("DiagnosticsStatus"), []string{ // 7.24
			idle, "Uploaded", "UploadFailed", "Uploading",
		}},
		{enums.ByName("FirmwareStatus"), []string{ // 7.25
			"Downloaded", "DownloadFailed", "Downloading", idle,
			"InstallationFailed", "Installing", "Installed",
		}},
	}
}

// checkEnum checks that an enumeration holds UNSPECIFIED as 0 and then
// exactly the spec values, in the spec's order, numbered from 1.
func checkEnum(t *testing.T, entry specEnum) {
	t.Helper()

	values := entry.enum.Values()
	got := make([]string, values.Len())

	for index := range got {
		got[index] = string(values.Get(index).Name())

		if int(values.Get(index).Number()) != index {
			t.Errorf("%s: %s is not %d",
				entry.enum.FullName(), got[index], index)
		}
	}

	want := make([]string, len(entry.spec)+unspecifiedCount)
	want[unspecified] = protoValue(entry.enum, "Unspecified")

	for index, value := range entry.spec {
		number := index + unspecifiedCount
		want[number] = protoValue(entry.enum, value)
		checkSpecValue(t, values.ByNumber(protoreflect.EnumNumber(number)),
			value)
	}

	if !slices.Equal(got, want) {
		t.Errorf("%s = %v, want %v", entry.enum.FullName(), got, want)
	}
}

// checkSpecValue checks the option spec_value.
func checkSpecValue(
	t *testing.T, value protoreflect.EnumValueDescriptor, want string,
) {
	t.Helper()

	if value == nil {
		t.Errorf("no value for %s", want)

		return
	}

	got, _ := specoption.Value(value)
	if got != want {
		t.Errorf("%s: spec value %q, want %q", value.FullName(), got, want)
	}
}

// Each enumeration holds UNSPECIFIED as 0 and then exactly the spec values
// (OCPP 1.6, chapter 7).
func TestEnums_specValues(t *testing.T) {
	t.Parallel()

	enums := slices.Concat(
		typesEnums(), eventsEnums(), securityEnums(),
	)

	for _, entry := range enums {
		if entry.enum == nil {
			t.Fatal("enumeration not found")
		}

		checkEnum(t, entry)
	}
}
