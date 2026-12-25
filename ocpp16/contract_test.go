//go:build !functional && !integration

package ocpp16_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocppapi/ocpp16/command"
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
	failed   = "Failed"
	idle     = "Idle"
	// Names that several operations or enumerations share.
	stationID          = "stationId"
	connectorID        = "connectorId"
	statusField        = "status"
	location           = "location"
	idTag              = "idTag"
	requestID          = "requestId"
	retries            = "retries"
	retryInterval      = "retryInterval"
	dataTransfer       = "DataTransfer"
	notSupported       = "NotSupported"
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

// The Command API has one RPC per operation that the Central System initiates
// (OCPP 1.6, chapter 5, then the Security Whitepaper, chapter 5), named as the
// spec names it.
func TestCommandService_operations(t *testing.T) {
	t.Parallel()

	got := methods(t, command.File_ocppapi_ocpp16_command_v1_command_proto)
	want := []string{
		"CancelReservation",
		"ChangeAvailability",
		"ChangeConfiguration",
		"ClearCache",
		"ClearChargingProfile",
		dataTransfer,
		"GetCompositeSchedule",
		"GetConfiguration",
		"GetDiagnostics",
		"GetLocalListVersion",
		"RemoteStartTransaction",
		"RemoteStopTransaction",
		"ReserveNow",
		"Reset",
		"SendLocalList",
		"SetChargingProfile",
		"TriggerMessage",
		"UnlockConnector",
		"UpdateFirmware",
		"CertificateSigned",
		"DeleteCertificate",
		"ExtendedTriggerMessage",
		"GetInstalledCertificateIds",
		"GetLog",
		"InstallCertificate",
		"SignedUpdateFirmware",
	}

	if !slices.Equal(got, want) {
		t.Errorf("CommandService = %v, want %v", got, want)
	}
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

// The Events API has one server stream.
func TestEventsService_subscribe(t *testing.T) {
	t.Parallel()

	file := events.File_ocppapi_ocpp16_events_v1_events_proto

	got := methods(t, file)
	if !slices.Equal(got, []string{"Subscribe"}) {
		t.Fatalf("EventsService = %v, want [Subscribe]", got)
	}

	method := file.Services().Get(firstService).Methods().ByName("Subscribe")
	if !method.IsStreamingServer() || method.IsStreamingClient() {
		t.Error("Subscribe must be a server stream")
	}
}

// Every request of the Command, Data and Decider APIs names the Charge Point in
// field 1, station_id (OCPP-J 1.6, section 3.1.1).
func TestRequests_stationID(t *testing.T) {
	t.Parallel()

	files := []protoreflect.FileDescriptor{
		command.File_ocppapi_ocpp16_command_v1_command_proto,
		data.File_ocppapi_ocpp16_data_v1_data_proto,
		decider.File_ocppapi_ocpp16_decider_v1_decider_proto,
	}

	for _, file := range files {
		list := file.Services().Get(firstService).Methods()
		for i := range list.Len() {
			input := list.Get(i).Input()

			field := input.Fields().ByNumber(stationIDField)
			if field == nil || field.Name() != "station_id" ||
				field.Kind() != protoreflect.StringKind {
				t.Errorf("%s: field 1 is not station_id", input.FullName())
			}
		}
	}
}

// specFields is a message and the spec's field names for it, after the
// station id of a request.
type specFields struct {
	message protoreflect.ProtoMessage
	want    []string
}

// commandFields lists messages of package command.
func commandFields() []specFields {
	return []specFields{
		{
			new(command.ClearChargingProfileRequest),
			[]string{
				stationID, "id", connectorID, "chargingProfilePurpose",
				"stackLevel",
			},
		},
		{
			new(command.GetCompositeScheduleRequest),
			[]string{
				stationID, connectorID, "duration", "chargingRateUnit",
			},
		},
		{
			new(command.GetCompositeScheduleResponse),
			[]string{
				statusField, connectorID, "scheduleStart", "chargingSchedule",
			},
		},
		{
			new(command.SetChargingProfileRequest),
			[]string{stationID, connectorID, "csChargingProfiles"},
		},
		{
			new(command.RemoteStartTransactionRequest),
			[]string{stationID, connectorID, idTag, "chargingProfile"},
		},
		{
			new(command.ReserveNowRequest),
			[]string{
				stationID, connectorID, "expiryDate", idTag,
				"parentIdTag", "reservationId",
			},
		},
		{
			new(command.SendLocalListRequest),
			[]string{
				stationID, "listVersion", "localAuthorizationList",
				"updateType",
			},
		},
		{
			new(command.GetDiagnosticsRequest),
			[]string{
				stationID, location, retries, retryInterval,
				"startTime", "stopTime",
			},
		},
		{
			new(command.UpdateFirmwareRequest),
			[]string{
				stationID, location, retries, "retrieveDate",
				retryInterval,
			},
		},
	}
}

// securityFields lists messages of the Security Whitepaper (chapters 5 and 6).
func securityFields() []specFields {
	return []specFields{
		{
			new(command.CertificateSignedRequest),
			[]string{stationID, "certificateChain"},
		},
		{
			new(command.ExtendedTriggerMessageRequest),
			[]string{stationID, "requestedMessage", connectorID},
		},
		{
			new(decider.SignCertificateRequest),
			[]string{stationID, "csr"},
		},
		{
			new(command.GetLogRequest),
			[]string{
				stationID, "logType", requestID, retries, retryInterval, "log",
			},
		},
		{
			new(command.LogParametersType),
			[]string{"remoteLocation", "oldestTimestamp", "latestTimestamp"},
		},
		{
			new(command.SignedUpdateFirmwareRequest),
			[]string{stationID, retries, retryInterval, requestID, "firmware"},
		},
		{
			new(command.FirmwareType),
			[]string{
				location, "retrieveDateTime", "installDateTime",
				"signingCertificate", "signature",
			},
		},
		{
			new(command.CertificateHashDataType),
			[]string{
				"hashAlgorithm", "issuerNameHash", "issuerKeyHash",
				"serialNumber",
			},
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
		commandFields(), securityFields(), dataFields(), sharedFields(),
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

// commandEnum returns the named enumeration of package command.
//
//nolint:ireturn // protoreflect descriptors are interfaces.
func commandEnum(name protoreflect.Name) protoreflect.EnumDescriptor {
	return command.File_ocppapi_ocpp16_command_v1_command_proto.Enums().
		ByName(name)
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

// commandEnums lists the enumerations of package command (OCPP 1.6,
// chapter 7).
func commandEnums() []specEnum {
	return []specEnum{
		{commandEnum("AvailabilityType"), []string{ // 7.4
			"Inoperative", "Operative",
		}},
		{commandEnum("AvailabilityStatus"), []string{ // 7.3
			accepted, rejected, "Scheduled",
		}},
		{commandEnum("ConfigurationStatus"), []string{ // 7.22
			accepted, rejected, "RebootRequired", notSupported,
		}},
		{commandEnum("ClearCacheStatus"), []string{ // 7.20
			accepted, rejected,
		}},
		{commandEnum("ClearChargingProfileStatus"), []string{ // 7.21
			accepted, "Unknown",
		}},
		{commandEnum("GetCompositeScheduleStatus"), []string{ // 7.26
			accepted, rejected,
		}},
		{commandEnum("ChargingProfileStatus"), []string{ // 7.11
			accepted, rejected, notSupported,
		}},
		{commandEnum("RemoteStartStopStatus"), []string{ // 7.39
			accepted, rejected,
		}},
		{commandEnum("ResetType"), []string{"Hard", "Soft"}}, // 7.42
		{commandEnum("ResetStatus"), []string{ // 7.41
			accepted, rejected,
		}},
		{commandEnum("UnlockStatus"), []string{ // 7.46
			"Unlocked", "UnlockFailed", notSupported,
		}},
		{commandEnum("CancelReservationStatus"), []string{ // 7.5
			accepted, rejected,
		}},
		{commandEnum("ReservationStatus"), []string{ // 7.40
			accepted, "Faulted", "Occupied", rejected, "Unavailable",
		}},
		{commandEnum("UpdateType"), []string{ // 7.48
			"Differential", "Full",
		}},
		{commandEnum("UpdateStatus"), []string{ // 7.47
			accepted, failed, notSupported, "VersionMismatch",
		}},
		{commandEnum("MessageTrigger"), []string{ // 7.32
			bootNotification, "DiagnosticsStatusNotification",
			firmwareStatus, "Heartbeat", meterValues,
			statusNotification,
		}},
		{commandEnum("TriggerMessageStatus"), []string{ // 7.44
			accepted, rejected, "NotImplemented",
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
		{commandEnum("CertificateSignedStatusEnumType"), []string{ // 6.2
			accepted, rejected,
		}},
		{generic, []string{accepted, rejected}}, // 6.10
		{commandEnum("MessageTriggerEnumType"), []string{ // 6.16
			bootNotification, "LogStatusNotification",
			firmwareStatus, "Heartbeat", meterValues,
			"SignChargePointCertificate", statusNotification,
		}},
		{commandEnum("TriggerMessageStatusEnumType"), []string{ // 6.17
			accepted, rejected, "NotImplemented",
		}},
		{commandEnum("CertificateStatusEnumType"), []string{ // 6.3
			accepted, failed, rejected,
		}},
		{commandEnum("CertificateUseEnumType"), []string{ // 6.4
			"CentralSystemRootCertificate", "ManufacturerRootCertificate",
		}},
		{commandEnum("DeleteCertificateStatusEnumType"), []string{ // 6.7
			accepted, failed, "NotFound",
		}},
		{enums.ByName("FirmwareStatusEnumType"), []string{ // 6.8
			"Downloaded", "DownloadFailed", "Downloading",
			"DownloadScheduled", "DownloadPaused", idle,
			"InstallationFailed", "Installing", "Installed",
			"InstallRebooting", "InstallScheduled",
			"InstallVerificationFailed", "InvalidSignature",
			"SignatureVerified",
		}},
		{commandEnum("GetInstalledCertificateStatusEnumType"), []string{
			accepted, "NotFound", // 6.11
		}},
		{commandEnum("HashAlgorithmEnumType"), []string{ // 6.12
			"SHA256", "SHA384", "SHA512",
		}},
		{commandEnum("LogEnumType"), []string{ // 6.13
			"DiagnosticsLog", "SecurityLog",
		}},
		{commandEnum("LogStatusEnumType"), []string{ // 6.15
			accepted, rejected, "AcceptedCanceled",
		}},
		{commandEnum("UpdateFirmwareStatusEnumType"), []string{ // 6.18
			accepted, rejected, "AcceptedCanceled", "InvalidCertificate",
			"RevokedCertificate",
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

	for i := range got {
		got[i] = string(values.Get(i).Name())

		if int(values.Get(i).Number()) != i {
			t.Errorf("%s: %s is not %d", entry.enum.FullName(), got[i], i)
		}
	}

	want := make([]string, len(entry.spec)+unspecifiedCount)
	want[unspecified] = protoValue(entry.enum, "Unspecified")

	for i, value := range entry.spec {
		want[i+unspecifiedCount] = protoValue(entry.enum, value)
	}

	if !slices.Equal(got, want) {
		t.Errorf("%s = %v, want %v", entry.enum.FullName(), got, want)
	}
}

// Each enumeration holds UNSPECIFIED as 0 and then exactly the spec values
// (OCPP 1.6, chapter 7).
func TestEnums_specValues(t *testing.T) {
	t.Parallel()

	enums := slices.Concat(
		typesEnums(), commandEnums(), eventsEnums(), securityEnums(),
	)

	for _, entry := range enums {
		if entry.enum == nil {
			t.Fatal("enumeration not found")
		}

		checkEnum(t, entry)
	}
}
