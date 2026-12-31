//go:build !functional && !integration

package translate_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/internal/schemas"
	"github.com/evcorehq/ocppapi/ocpp21/types"
	"github.com/evcorehq/ocppapi/specjson"
	"github.com/evcorehq/ocppapi/translate"
	"google.golang.org/protobuf/proto"
)

func TestNew_ocpp16(t *testing.T) {
	t.Parallel()

	for _, entry := range calls16() {
		t.Run(entry.name, func(t *testing.T) {
			t.Parallel()
			checkCall(t, entry)
		})
	}
}

func checkCall(t *testing.T, entry sent) {
	t.Helper()

	call, err := translate.New(
		translate.OCPP16, request(t, entry.message, entry.request),
	)
	if err != nil {
		t.Fatal(err)
	}

	if call.Action != entry.action {
		t.Errorf("action %s, want %s", call.Action, entry.action)
	}

	if string(call.Payload) != entry.payload {
		t.Errorf("payload\ngot  %s\nwant %s",
			call.Payload, entry.payload)
	}

	if !slices.Equal(call.Omitted, entry.omitted) {
		t.Errorf("omitted %q, want %q", call.Omitted, entry.omitted)
	}

	// The official schema decides whether the rule is right.
	err = schemas.CheckRequest(
		string(translate.OCPP16), call.Action, call.Payload,
	)
	if err != nil {
		t.Errorf("schema: %v", err)
	}
}

// refused is a request that a station cannot get, and the field to blame.
type refused struct {
	name    string
	version translate.Version
	action  string
	request string
	field   string
}

const (
	driver = `"idToken":{"idToken":"A","type":"Central"}`
	start  = `"remoteStartId":1,` + driver
	custom = `"customData":{"vendorId":"v"}`
	nobody = `"idToken":{"idToken":"","type":"NoAuthorization"}`
)

//nolint:funlen,revive // one entry for each rule
func refusals() []refused {
	const (
		v16  = translate.OCPP16
		v201 = translate.OCPP201
		v21  = translate.OCPP21
	)

	list := func(info string) string {
		return `{"versionNumber":1,"updateType":"Full",` +
			`"localAuthorizationList":[{` + driver +
			`,"idTokenInfo":` + info + `}]}`
	}
	profile := func(purpose, period, more string) string {
		return `{"evseId":1,"chargingProfile":` +
			profile21(purpose, period, more) + `}`
	}

	return []refused{
		{
			"customData", v16, "ClearCache",
			`{"customData":{"vendorId":"v"}}`, "customData",
		},
		{
			"V2G certificate", v16, "CertificateSigned",
			`{"certificateChain":"PEM","certificateType":"V2GCertificate"}`,
			"certificateType",
		},
		{
			"requestId of a certificate", v16, "CertificateSigned",
			`{"certificateChain":"PEM","requestId":1}`, "requestId",
		},
		{
			"second connector of an EVSE", v16, "ChangeAvailability",
			`{"evse":{"id":1,"connectorId":2},"operationalStatus":"Operative"}`,
			"evse.connectorId",
		},
		{
			"EVSE 0", v16, "ChangeAvailability",
			`{"evse":{"id":0},"operationalStatus":"Operative"}`, "evse.id",
		},
		{
			"EVSE -1", v16, "ChangeAvailability",
			`{"evse":{"id":-1},"operationalStatus":"Operative"}`, "evse.id",
		},
		{
			"start without an authorization", v16, "RequestStartTransaction",
			`{"remoteStartId":1,` + nobody + `}`, "idToken.type",
		},
		{
			"token of a type without an identifier", v16,
			"RequestStartTransaction",
			`{"remoteStartId":1,"idToken":{"idToken":"A",` +
				`"type":"NoAuthorization"}}`, "idToken.type",
		},
		{
			"reservation without an identifier", v16, "ReserveNow",
			`{"id":1,"expiryDateTime":"2026-12-29T10:00:00Z",` + nobody + `}`,
			"idToken.type",
		},
		{
			"purpose of a criterion", v16, "ClearChargingProfile",
			`{"chargingProfileCriteria":{"chargingProfilePurpose":` +
				`"PriorityCharging"}}`,
			"chargingProfileCriteria.chargingProfilePurpose",
		},
		{
			"data that is no text", v16, "DataTransfer",
			`{"vendorId":"v","data":{"a":1}}`, "data",
		},
		{
			"data null", v16, "DataTransfer", `{"vendorId":"v","data":null}`,
			"data",
		},
		{
			"customData of an EVSE", v16, "ChangeAvailability",
			`{"evse":{"id":1,` + custom + `},"operationalStatus":"Operative"}`,
			"evse.customData",
		},
		{
			"customData of a criterion", v16, "ClearChargingProfile",
			`{"chargingProfileCriteria":{` + custom + `}}`,
			"chargingProfileCriteria.customData",
		},
		{
			"customData of a hash", v16, "DeleteCertificate",
			`{"certificateHashData":{` + custom + `,` + hash[1:] + `}`,
			"certificateHashData.customData",
		},
		{
			"customData of a log", v16, "GetLog",
			`{"logType":"SecurityLog","requestId":1,` +
				`"log":{"remoteLocation":"x",` + custom + `}}`,
			"log.customData",
		},
		{
			"customData of a list entry", v16, "SendLocalList",
			`{"versionNumber":1,"updateType":"Full",` +
				`"localAuthorizationList":[{` + driver + `,` + custom + `}]}`,
			"localAuthorizationList[0].customData",
		},
		{
			"customData of a profile", v16, "SetChargingProfile",
			`{"evseId":1,"chargingProfile":{` + custom + `,` +
				profile21("TxProfile", period21, "")[1:] + `}`,
			"chargingProfile.customData",
		},
		{
			"two certificate types", v16, "GetInstalledCertificateIds",
			`{"certificateType":["CSMSRootCertificate",` +
				`"ManufacturerRootCertificate"]}`, "certificateType",
		},
		{
			"no certificate type", v16, "GetInstalledCertificateIds",
			`{}`, "certificateType",
		},
		{
			"certificate type", v16, "GetInstalledCertificateIds",
			`{"certificateType":["MORootCertificate"]}`, "certificateType[0]",
		},
		{
			"certificate to install", v16, "InstallCertificate",
			`{"certificateType":"V2GRootCertificate","certificate":"PEM"}`,
			"certificateType",
		},
		{
			"log type", v16, "GetLog",
			`{"logType":"DataCollectorLog","requestId":1,` +
				`"log":{"remoteLocation":"x"}}`, "logType",
		},
		{
			"group of a start", v16, "RequestStartTransaction",
			`{` + start + `,"groupIdToken":{"idToken":"G","type":"Central"}}`,
			"groupIdToken",
		},
		{
			"idToken of 21 characters", v16, "RequestStartTransaction",
			`{"remoteStartId":1,"idToken":` +
				`{"idToken":"123456789012345678901","type":"Central"}}`,
			"idToken.idToken",
		},
		{
			"additionalInfo", v16, "RequestStartTransaction",
			`{"remoteStartId":1,"idToken":{"idToken":"A","type":"Central",` +
				`"additionalInfo":[{"additionalIdToken":"B","type":"C"}]}}`,
			"idToken.additionalInfo",
		},
		{
			"transaction id that is no integer", v16, "RequestStopTransaction",
			`{"transactionId":"a1"}`, "transactionId",
		},
		{
			"transaction id with a leading zero", v16, "RequestStopTransaction",
			`{"transactionId":"042"}`, "transactionId",
		},
		{
			"transaction id above int32", v16, "RequestStopTransaction",
			`{"transactionId":"2147483648"}`, "transactionId",
		},
		{
			"connectorType", v16, "ReserveNow",
			`{"id":1,"expiryDateTime":"2026-12-29T10:00:00Z",` + driver +
				`,"connectorType":"cCCS2"}`, "connectorType",
		},
		{"OnIdle", v16, "Reset", `{"type":"OnIdle"}`, "type"},
		{
			"ImmediateAndResume", v16, "Reset",
			`{"type":"ImmediateAndResume"}`, "type",
		},
		{
			"reset of one EVSE", v16, "Reset", `{"type":"Hard","evseId":1}`,
			"evseId",
		},
		{
			"status of a list", v16, "SendLocalList",
			list(`{"status":"NoCredit"}`),
			"localAuthorizationList[0].idTokenInfo.status",
		},
		{
			"language of a list", v16, "SendLocalList",
			list(`{"status":"Accepted","language1":"es"}`),
			"localAuthorizationList[0].idTokenInfo.language1",
		},
		{
			"purpose", v16, "SetChargingProfile",
			profile("LocalGeneration", period21, ""),
			"chargingProfile.chargingProfilePurpose",
		},
		{
			"setpoint", v16, "SetChargingProfile",
			profile("TxProfile", `{"startPeriod":0,"setpoint":1}`, ""),
			"chargingProfile.chargingSchedule[0]." +
				"chargingSchedulePeriod[0].limit",
		},
		{
			"limit and setpoint", v16, "SetChargingProfile",
			profile("TxProfile",
				`{"startPeriod":0,"limit":1,"setpoint":1}`, ""),
			"chargingProfile.chargingSchedule[0]." +
				"chargingSchedulePeriod[0].setpoint",
		},
		{
			"powerTolerance", v16, "SetChargingProfile",
			profile("TxProfile", period21, `,"powerTolerance":1`),
			"chargingProfile.chargingSchedule[0].powerTolerance",
		},
		{
			"two schedules", v16, "SetChargingProfile",
			`{"evseId":1,"chargingProfile":{"id":1,"stackLevel":0,` +
				`"chargingProfilePurpose":"TxProfile",` +
				`"chargingProfileKind":"Relative","chargingSchedule":[` +
				`{"id":1,"chargingRateUnit":"A","chargingSchedulePeriod":[` +
				period21 + `]},{"id":2,"chargingRateUnit":"A",` +
				`"chargingSchedulePeriod":[` + period21 + `]}]}}`,
			"chargingProfile.chargingSchedule",
		},
		{
			"kind", v16, "SetChargingProfile",
			`{"evseId":1,"chargingProfile":{"id":1,"stackLevel":0,` +
				`"chargingProfilePurpose":"TxProfile",` +
				`"chargingProfileKind":"Dynamic","chargingSchedule":[` +
				`{"id":1,"chargingRateUnit":"A","chargingSchedulePeriod":[` +
				`{"startPeriod":0,"limit":1}]}]}}`,
			"chargingProfile.chargingProfileKind",
		},
		{
			"trigger", v16, "TriggerMessage",
			`{"requestedMessage":"TransactionEvent"}`, "requestedMessage",
		},
		{
			"meter values of the Charge Point", v16, "TriggerMessage",
			`{"requestedMessage":"MeterValues","evse":{"id":0}}`, "evse.id",
		},
		{
			"connector of the Charge Point", v16, "TriggerMessage",
			`{"requestedMessage":"StatusNotification",` +
				`"evse":{"id":0,"connectorId":1}}`, "evse.connectorId",
		},
		{
			"customTrigger", v16, "TriggerMessage",
			`{"requestedMessage":"CustomTrigger","customTrigger":"x"}`,
			"requestedMessage",
		},
		{
			"connector 2", v16, "UnlockConnector",
			`{"evseId":1,"connectorId":2}`, "connectorId",
		},
		{
			"installDateTime without a signature", v16, "UpdateFirmware",
			`{"requestId":1,"firmware":{"location":"x","retrieveDateTime":` +
				`"2026-12-29T10:00:00Z",` +
				`"installDateTime":"2026-12-29T10:00:00Z"}}`,
			"firmware.installDateTime",
		},
		{
			"signature without a certificate", v16, "UpdateFirmware",
			`{"requestId":1,"firmware":{"location":"x","retrieveDateTime":` +
				`"2026-12-29T10:00:00Z","signature":"S"}}`,
			"firmware.signingCertificate",
		},
		{
			"certificate without a signature", v16, "UpdateFirmware",
			`{"requestId":1,"firmware":{"location":"x","retrieveDateTime":` +
				`"2026-12-29T10:00:00Z","signingCertificate":"PEM"}}`,
			"firmware.signature",
		},
		{"Soft", v201, "Reset", `{"type":"Soft"}`, "type"},
		{
			"value of 2.1", v201, "Reset", `{"type":"ImmediateAndResume"}`,
			"type",
		},
		{
			"trigger of 1.6", v201, "TriggerMessage",
			`{"requestedMessage":"DiagnosticsStatusNotification"}`,
			"requestedMessage",
		},
		{
			"secure trigger of 1.6 on 2.0.1", v201, "TriggerMessage",
			`{"requestedMessage":"SignedFirmwareStatusNotification"}`,
			"requestedMessage",
		},
		{
			"secure trigger of 1.6 on 2.1", v21, "TriggerMessage",
			`{"requestedMessage":"SignedFirmwareStatusNotification"}`,
			"requestedMessage",
		},
		{
			"field of 2.1", v201, "TriggerMessage",
			`{"requestedMessage":"Heartbeat","customTrigger":"x"}`,
			"customTrigger",
		},
		{
			"field of 2.1 in a list", v201, "SetChargingProfile",
			profile("TxProfile",
				`{"startPeriod":0,"limit":1,"setpoint":1}`, ""),
			"chargingProfile.chargingSchedule[0]." +
				"chargingSchedulePeriod[0].setpoint",
		},
		{
			"field that 2.0.1 requires", v201, "SetChargingProfile",
			profile("TxProfile", `{"startPeriod":0}`, ""),
			"chargingProfile.chargingSchedule[0]." +
				"chargingSchedulePeriod[0].limit",
		},
		{"Hard", v21, "Reset", `{"type":"Hard"}`, "type"},
		{"no type in 2.1", v21, "Reset", `{"evseId":1}`, "type"},
	}
}

func TestNew_refusesField(t *testing.T) {
	t.Parallel()

	for _, entry := range refusals() {
		t.Run(entry.name, func(t *testing.T) {
			t.Parallel()
			checkRefusal(t, entry)
		})
	}
}

func checkRefusal(t *testing.T, entry refused) {
	t.Helper()

	_, err := translate.New(
		entry.version, request(t, entry.action, entry.request),
	)

	fault, ok := errors.AsType[*translate.FieldError](err)
	if !ok {
		t.Fatalf("got %v, want a *translate.FieldError", err)
	}

	if fault.Field != entry.field {
		t.Errorf("field %q, want %q (%v)",
			fault.Field, entry.field, err)
	}

	if fault.Version != entry.version {
		t.Errorf("version %s, want %s", fault.Version, entry.version)
	}
}

// OCPP 1.6 requires a field that OCPP 2.1 requires too, although the JSON of
// the API can be without it: an enumeration, a dateTime or an object.
func TestNew_required(t *testing.T) {
	t.Parallel()

	const moment = `"2026-12-29T10:00:00Z"`

	for _, entry := range []struct {
		action  string
		request string
		field   string
	}{
		{"ChangeAvailability", `{}`, "operationalStatus"},
		{"DeleteCertificate", `{}`, "certificateHashData"},
		{
			"DeleteCertificate",
			`{"certificateHashData":{"issuerNameHash":"a",` +
				`"issuerKeyHash":"b","serialNumber":"c"}}`,
			"certificateHashData.hashAlgorithm",
		},
		{"GetLog", `{"requestId":1,"logType":"SecurityLog"}`, "log"},
		{"GetLog", `{"requestId":1,"log":{"remoteLocation":"x"}}`, "logType"},
		{"InstallCertificate", `{"certificate":"PEM"}`, "certificateType"},
		{"RequestStartTransaction", `{"remoteStartId":1}`, "idToken"},
		{"ReserveNow", `{"id":1,"expiryDateTime":` + moment + `}`, "idToken"},
		{"ReserveNow", `{"id":1,` + driver + `}`, "expiryDateTime"},
		{"Reset", `{}`, "type"},
		{"SendLocalList", `{"versionNumber":1}`, "updateType"},
		{
			"SendLocalList",
			`{"versionNumber":1,"updateType":"Full",` +
				`"localAuthorizationList":[{}]}`,
			"localAuthorizationList[0].idToken",
		},
		{
			"SendLocalList",
			`{"versionNumber":1,"updateType":"Full",` +
				`"localAuthorizationList":[{` + driver + `,"idTokenInfo":{}}]}`,
			"localAuthorizationList[0].idTokenInfo.status",
		},
		{"SetChargingProfile", `{"evseId":1}`, "chargingProfile"},
		{"TriggerMessage", `{}`, "requestedMessage"},
		{"UpdateFirmware", `{"requestId":1}`, "firmware"},
		{
			"UpdateFirmware", `{"requestId":1,"firmware":{"location":"x"}}`,
			"firmware.retrieveDateTime",
		},
	} {
		t.Run(entry.action+" "+entry.field, func(t *testing.T) {
			t.Parallel()
			checkRefusal(t, refused{
				"", translate.OCPP16, entry.action, entry.request, entry.field,
			})
		})
	}
}

// The fields that ChargingProfile requires in both versions (section 7.8).
func TestNew_requiredProfile(t *testing.T) {
	t.Parallel()

	const (
		kind     = `"chargingProfileKind":"Absolute"`
		purpose  = `,"chargingProfilePurpose":"TxProfile"`
		start    = `{"evseId":1,"chargingProfile":{"id":1,"stackLevel":0,`
		schedule = `"chargingSchedule":[{"id":1,"chargingRateUnit":"A",` +
			`"chargingSchedulePeriod":[{"startPeriod":0,"limit":1}]}]`
	)

	for _, entry := range []struct{ field, content string }{
		{
			"chargingProfile.chargingProfilePurpose",
			kind + "," + schedule,
		},
		{
			"chargingProfile.chargingProfileKind",
			`"chargingProfilePurpose":"TxProfile",` + schedule,
		},
		{"chargingProfile.chargingSchedule", kind + purpose},
		{
			"chargingProfile.chargingSchedule[0].chargingRateUnit",
			kind + purpose + `,"chargingSchedule":` +
				`[{"id":1,"chargingSchedulePeriod":[` + period21 + `]}]`,
		},
		{
			"chargingProfile.chargingSchedule[0].chargingSchedulePeriod",
			kind + purpose +
				`,"chargingSchedule":[{"id":1,"chargingRateUnit":"A"}]`,
		},
	} {
		t.Run(entry.field, func(t *testing.T) {
			t.Parallel()
			checkRefusal(t, refused{
				"", translate.OCPP16, "SetChargingProfile",
				start + entry.content + "}}", entry.field,
			})
		})
	}
}

// Each trigger of OCPP 1.6 (section 7.32) and of the Security Whitepaper
// (section 6.16) has a value in the API.
func TestNew_triggers(t *testing.T) {
	t.Parallel()

	const core, extended = "TriggerMessage", "ExtendedTriggerMessage"

	for trigger, want := range map[string]struct{ action, value string }{
		"BootNotification": {core, "BootNotification"},
		"DiagnosticsStatusNotification": {
			core, "DiagnosticsStatusNotification",
		},
		"FirmwareStatusNotification": {core, "FirmwareStatusNotification"},
		"Heartbeat":                  {core, "Heartbeat"},
		"MeterValues":                {core, "MeterValues"},
		"StatusNotification":         {core, "StatusNotification"},
		"LogStatusNotification":      {extended, "LogStatusNotification"},
		"SignChargingStationCertificate": {
			extended, "SignChargePointCertificate",
		},
		// L01.FR.28 and L01.FR.29.
		"SignedFirmwareStatusNotification": {
			extended, "FirmwareStatusNotification",
		},
	} {
		t.Run(trigger, func(t *testing.T) {
			t.Parallel()
			checkCall(t, sent{
				name: trigger, message: core,
				request: `{"requestedMessage":"` + trigger + `"}`,
				action:  want.action,
				payload: `{"requestedMessage":"` + want.value + `"}`,
				omitted: nil,
			})
		})
	}
}

// AuthorizationStatus (section 7.2) has the values of OCPP 2.1 with the same
// meaning. Unknown is Invalid there.
func TestNew_authorizationStatus(t *testing.T) {
	t.Parallel()

	for status, want := range map[string]string{
		"Accepted": "Accepted", "Blocked": "Blocked", "Expired": "Expired",
		"Invalid": "Invalid", "ConcurrentTx": "ConcurrentTx",
		"Unknown": "Invalid",
	} {
		t.Run(status, func(t *testing.T) {
			t.Parallel()
			checkCall(t, sent{
				name: status, message: "SendLocalList",
				request: `{"versionNumber":1,"updateType":"Full",` +
					`"localAuthorizationList":[{` + driver +
					`,"idTokenInfo":{"status":"` + status + `"}}]}`,
				action: "SendLocalList",
				payload: `{"listVersion":1,"localAuthorizationList":[` +
					`{"idTag":"A","idTagInfo":{"status":"` + want + `"}}],` +
					`"updateType":"Full"}`,
				omitted: []string{"localAuthorizationList[0].idToken.type"},
			})
		})
	}
}

// A gRPC caller can send a number that is no value of the enumeration.
func TestNew_refusesNumber(t *testing.T) {
	t.Parallel()

	const unknown = 99

	message := new(command.ResetRequest)
	message.Type = unknown

	for _, version := range []translate.Version{
		translate.OCPP16, translate.OCPP201, translate.OCPP21,
	} {
		_, err := translate.New(version, message)

		fault, ok := errors.AsType[*translate.FieldError](err)
		if !ok || fault.Field != "type" || fault.Version != version {
			t.Errorf("%s: got %v, want an error of type", version, err)
		}
	}
}

func TestNew_refusesAction(t *testing.T) {
	t.Parallel()

	for name, entry := range map[string]struct {
		version translate.Version
		request proto.Message
	}{
		"GetVariables on 1.6": {
			translate.OCPP16, new(command.GetVariablesRequest),
		},
		"SetDefaultTariff on 2.0.1": {
			translate.OCPP201, new(command.SetDefaultTariffRequest),
		},
		"NotifyWebPaymentStarted on 2.0.1": {
			translate.OCPP201, new(command.NotifyWebPaymentStartedRequest),
		},
		"PublishFirmware on 1.6": {
			translate.OCPP16, new(command.PublishFirmwareRequest),
		},
		"UnpublishFirmware on 1.6": {
			translate.OCPP16, new(command.UnpublishFirmwareRequest),
		},
		"GetConfiguration on 2.0.1": {
			translate.OCPP201, new(command.GetConfigurationRequest),
		},
		"ChangeConfiguration on 2.1": {
			translate.OCPP21, new(command.ChangeConfigurationRequest),
		},
		"no version": {"3.0", new(command.ClearCacheRequest)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := translate.New(entry.version, entry.request)
			if !errors.Is(err, translate.ErrAction) {
				t.Errorf("got %v, want ErrAction", err)
			}
		})
	}
}

// A station of OCPP 2.x gets the fields as the caller gave them. The firmware
// of a Local Controller (use cases L03 and L04) is in OCPP 2.0.1 too, and the
// web payment (C25) is new in OCPP 2.1.
func TestNew_ocpp2x(t *testing.T) {
	t.Parallel()

	const (
		reset = `{"customData":{"more":1,"vendorId":"v"},"evseId":1,` +
			`"type":"OnIdle"}`
		publish = `{"checksum":"0123456789abcdef0123456789abcdef",` +
			`"location":"https://example.com/f","requestId":3,"retries":0}`
		unpublish = `{"checksum":"0123456789abcdef0123456789abcdef"}`
		payment   = `{"evseId":1,"timeout":60}`
	)

	for name, entry := range map[string]struct {
		version translate.Version
		action  string
		text    string
	}{
		"reset on 2.0.1":   {translate.OCPP201, "Reset", reset},
		"reset on 2.1":     {translate.OCPP21, "Reset", reset},
		"publish on 2.0.1": {translate.OCPP201, "PublishFirmware", publish},
		"publish on 2.1":   {translate.OCPP21, "PublishFirmware", publish},
		"unpublish on 2.0.1": {
			translate.OCPP201, "UnpublishFirmware", unpublish,
		},
		"unpublish on 2.1": {translate.OCPP21, "UnpublishFirmware", unpublish},
		"web payment on 2.1": {
			translate.OCPP21, "NotifyWebPaymentStarted", payment,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkSame(t, entry.version, entry.action, entry.text)
		})
	}
}

// checkSame checks that the station gets the fields of the request unchanged.
func checkSame(
	t *testing.T, version translate.Version, action, text string,
) {
	t.Helper()

	call, err := translate.New(version, request(t, action, text))
	if err != nil {
		t.Fatal(err)
	}

	if call.Action != action || string(call.Payload) != text ||
		call.Omitted != nil {
		t.Errorf("got %+v", call)
	}
}

// The path gives the station id. It is not a field of the spec.
func TestNew_stationID(t *testing.T) {
	t.Parallel()

	message := new(command.ClearCacheRequest)
	message.StationId = "CS001"

	for _, version := range []translate.Version{
		translate.OCPP16, translate.OCPP201, translate.OCPP21,
	} {
		call, err := translate.New(version, message)
		if err != nil {
			t.Fatal(err)
		}

		if string(call.Payload) != "{}" {
			t.Errorf("OCPP %s: payload %s", version, call.Payload)
		}
	}
}

// answered is the answer of an OCPP 1.6 station and the response of the API.
type answered struct {
	name    string
	action  string
	request string
	answer  string
	want    string
}

//nolint:funlen,revive // one entry for each answer
func answers16() []answered {
	const (
		periods  = `"chargingSchedulePeriod":[{"limit":16,"startPeriod":0}]`
		firmware = `"firmware":{"location":"x",` +
			`"retrieveDateTime":"2026-12-29T10:00:00Z"`
	)

	return []answered{
		{
			"reset", "Reset", `{"type":"Hard"}`, `{"status":"Rejected"}`,
			`"status":"Rejected"`,
		},
		{
			"unlock", "UnlockConnector", `{"evseId":1,"connectorId":1}`,
			`{"status":"NotSupported"}`, `"status":"NotSupported"`,
		},
		{
			"local list",
			"SendLocalList",
			`{"versionNumber":1,"updateType":"Full"}`,
			`{"status":"NotSupported"}`,
			`"status":"NotSupported"`,
		},
		{
			"version of the list",
			"GetLocalListVersion",
			`{}`,
			`{"listVersion":12}`,
			`"versionNumber":12`,
		},
		// D02.FR.03 of OCPP 2.1.
		{
			"no local list", "GetLocalListVersion", `{}`, `{"listVersion":-1}`,
			`"versionNumber":0`,
		},
		{
			"composite schedule",
			"GetCompositeSchedule",
			`{"evseId":1,"duration":60}`,
			`{"status":"Accepted","connectorId":1,` +
				`"scheduleStart":"2026-12-29T10:00:00Z","chargingSchedule":` +
				`{"duration":60,"chargingRateUnit":"A","minChargingRate":6,` +
				periods + `}}`,
			`"schedule":{"chargingRateUnit":"A",` + periods +
				`,"duration":60,"evseId":1,` +
				`"scheduleStart":"2026-12-29T10:00:00Z"},"status":"Accepted"`,
		},
		{
			"composite schedule without optional fields",
			"GetCompositeSchedule",
			`{"evseId":1,"duration":60}`,
			`{"status":"Accepted","chargingSchedule":` +
				`{"chargingRateUnit":"A",` + periods + `}}`,
			`"schedule":{"chargingRateUnit":"A",` + periods +
				`},"status":"Accepted"`,
		},
		{
			"no composite schedule",
			"GetCompositeSchedule",
			`{"evseId":1,"duration":60}`,
			`{"status":"Rejected"}`,
			`"status":"Rejected"`,
		},
		{
			"installed certificates", "GetInstalledCertificateIds",
			`{"certificateType":["CSMSRootCertificate"]}`,
			`{"status":"Accepted","certificateHashData":[` + hash + `]}`,
			`"certificateHashDataChain":[{"certificateHashData":` + hash +
				`,"certificateType":"CSMSRootCertificate"}],` +
				`"status":"Accepted"`,
		},
		{
			"two installed certificates", "GetInstalledCertificateIds",
			`{"certificateType":["ManufacturerRootCertificate"]}`,
			`{"status":"Accepted","certificateHashData":[` + hash + `,` +
				otherHash + `]}`,
			`"certificateHashDataChain":[{"certificateHashData":` + hash +
				`,"certificateType":"ManufacturerRootCertificate"},` +
				`{"certificateHashData":` + otherHash +
				`,"certificateType":"ManufacturerRootCertificate"}],` +
				`"status":"Accepted"`,
		},
		{
			"no installed certificate", "GetInstalledCertificateIds",
			`{"certificateType":["CSMSRootCertificate"]}`,
			`{"status":"NotFound"}`, `"status":"NotFound"`,
		},
		// UpdateFirmware.conf has no field (section 6.56).
		{
			"firmware",
			"UpdateFirmware",
			`{"requestId":1,` + firmware + `}}`,
			`{}`,
			``,
		},
		{
			"signed firmware", "UpdateFirmware",
			`{"requestId":1,` + firmware +
				`,"signingCertificate":"PEM","signature":"S"}}`,
			`{"status":"RevokedCertificate"}`,
			`"status":"RevokedCertificate"`,
		},
		{
			"data", "DataTransfer", `{"vendorId":"v"}`,
			`{"status":"Accepted","data":"x"}`,
			`"data":"x","status":"Accepted"`,
		},
		{
			"log", "GetLog", `{"logType":"SecurityLog","requestId":1,` +
				`"log":{"remoteLocation":"x"}}`,
			`{"status":"Accepted","filename":"f"}`,
			`"filename":"f","status":"Accepted"`,
		},
		{
			"diagnostics",
			"GetDiagnostics",
			`{"location":"x"}`,
			`{"fileName":"f"}`,
			`"fileName":"f"`,
		},
		{
			"configuration", "GetConfiguration", `{"key":["A","B"]}`,
			`{"configurationKey":[{"key":"A","readonly":true}],` +
				`"unknownKey":["B"]}`,
			`"configurationKey":[{"key":"A","readonly":true}],` +
				`"unknownKey":["B"]`,
		},
	}
}

func TestResponse_ocpp16(t *testing.T) {
	t.Parallel()

	for _, entry := range answers16() {
		t.Run(entry.name, func(t *testing.T) {
			t.Parallel()
			checkAnswer(t, entry)
		})
	}
}

func checkAnswer(t *testing.T, entry answered) {
	t.Helper()

	call, err := translate.New(
		translate.OCPP16, request(t, entry.action, entry.request),
	)
	if err != nil {
		t.Fatal(err)
	}

	response := newMessage(t, entry.action+"Response")

	err = call.Response([]byte(entry.answer), response)
	if err != nil {
		t.Fatal(err)
	}

	reflected := response.ProtoReflect()
	field := reflected.Descriptor().Fields().ByName("exchange")

	exchange, ok := reflected.Get(field).Message().
		Interface().(*command.Exchange)
	if !ok {
		t.Fatal("no exchange")
	}

	checkExchange(t, exchange, call, entry.answer)
	reflected.Clear(field)

	got, err := specjson.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != "{"+entry.want+"}" {
		t.Errorf("got  %s\nwant {%s}", got, entry.want)
	}
}

// checkExchange checks that the response shows the messages as they were.
func checkExchange(
	t *testing.T,
	exchange *command.Exchange,
	call *translate.Call,
	answer string,
) {
	t.Helper()

	want := &command.Exchange{
		OcppVersion: string(translate.OCPP16),
		Action:      call.Action,
		Request:     string(call.Payload),
		Response:    answer,
		Omitted:     call.Omitted,
	}
	if !proto.Equal(exchange, want) {
		t.Errorf("exchange\ngot  %v\nwant %v", exchange, want)
	}
}

func TestResponse_ocpp2x(t *testing.T) {
	t.Parallel()

	call, err := translate.New(
		translate.OCPP201, request(t, "Reset", `{"type":"OnIdle"}`),
	)
	if err != nil {
		t.Fatal(err)
	}

	response := new(command.ResetResponse)

	err = call.Response([]byte(
		`{"status":"Scheduled","statusInfo":{"reasonCode":"TxInProgress"}}`,
	), response)
	if err != nil {
		t.Fatal(err)
	}

	if response.GetStatus() !=
		types.ResetStatusEnumType_RESET_STATUS_ENUM_TYPE_SCHEDULED ||
		response.GetStatusInfo() == nil ||
		response.GetExchange().GetOcppVersion() != "2.0.1" {
		t.Errorf("got %v", response)
	}
}

// The message library of the version took the answer, and the station did what
// the request asked. So the caller gets the answer, also when its JSON has
// what a request of the API cannot have.
func TestResponse_looseJSON(t *testing.T) {
	t.Parallel()

	call, err := translate.New(
		translate.OCPP201, request(t, "Reset", `{"type":"OnIdle"}`),
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, answer := range []string{
		`{"status":"Rejected","status":"Accepted"}`,
		`{"status":"Accepted","customData":{"vendorId":"v","a":"\uD83D"}}`,
	} {
		response := new(command.ResetResponse)

		err := call.Response([]byte(answer), response)
		if err != nil || response.GetStatus() !=
			types.ResetStatusEnumType_RESET_STATUS_ENUM_TYPE_ACCEPTED ||
			response.GetExchange().GetResponse() != answer {
			t.Errorf("%s: got %v, %v", answer, response, err)
		}
	}
}

// The year 0000 is a dateTime of RFC 3339. A Timestamp starts at the year 1.
func TestResponse_earlyTime(t *testing.T) {
	t.Parallel()

	const (
		start  = `"scheduleStart":"0000-01-01T00:00:00Z"`
		period = `"chargingRateUnit":"A","chargingSchedulePeriod":[` +
			`{"startPeriod":0,"limit":16}]`
		schedule = `{"status":"Accepted","schedule":{"evseId":1,` +
			`"duration":60,` + start + `,` + period + `}}`
	)

	for version, answer := range map[translate.Version]string{
		translate.OCPP16: `{"status":"Accepted","connectorId":1,` + start +
			`,"chargingSchedule":{` + period + `}}`,
		translate.OCPP201: schedule,
		translate.OCPP21:  schedule,
	} {
		call, err := translate.New(version, request(
			t, "GetCompositeSchedule", `{"evseId":1,"duration":60}`,
		))
		if err != nil {
			t.Fatal(err)
		}

		response := new(command.GetCompositeScheduleResponse)

		err = call.Response([]byte(answer), response)
		if err != nil {
			t.Fatalf("OCPP %s: %v", version, err)
		}

		got := response.GetSchedule().GetScheduleStart().AsTime()
		if !got.IsZero() {
			t.Errorf("OCPP %s: got %v, want the first of the year 1",
				version, got)
		}
	}
}

// The payload null is an answer without fields. The exchange shows it as the
// station sent it.
func TestResponse_null(t *testing.T) {
	t.Parallel()

	const answer = "null"

	call, err := translate.New(
		translate.OCPP16, request(t, "GetConfiguration", `{}`),
	)
	if err != nil {
		t.Fatal(err)
	}

	response := new(command.GetConfigurationResponse)

	err = call.Response([]byte(answer), response)
	if err != nil {
		t.Fatal(err)
	}

	if got := response.GetExchange().GetResponse(); got != answer {
		t.Errorf("the exchange shows %q, want %q", got, answer)
	}
}

func TestResponse_refuses(t *testing.T) {
	t.Parallel()

	for name, answer := range map[string]string{
		"value that the version does not have": `{"status":"Perhaps"}`,
		"unknown field":                        `{"status":"Accepted","x":1}`,
		"no object":                            `[]`,
		"text after the object":                `{"status":"Accepted"}0`,
		"text after null":                      `null 0`,
		"vertical tab before null":             "\vnull",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkNoAnswer(t, answer)
		})
	}
}

func checkNoAnswer(t *testing.T, answer string) {
	t.Helper()

	call, err := translate.New(
		translate.OCPP16, request(t, "Reset", `{"type":"Hard"}`),
	)
	if err != nil {
		t.Fatal(err)
	}

	err = call.Response([]byte(answer), new(command.ResetResponse))
	if err == nil {
		t.Error("no error")
	}
}

// Response takes a response of the Command API only.
func TestResponse_otherMessage(t *testing.T) {
	t.Parallel()

	call, err := translate.New(
		translate.OCPP16, request(t, "ClearCache", `{}`),
	)
	if err != nil {
		t.Fatal(err)
	}

	err = call.Response([]byte(`{}`), new(command.ClearCacheRequest))
	if err == nil {
		t.Error("no error")
	}
}
