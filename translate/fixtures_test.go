//go:build !functional && !integration

package translate_test

import (
	"testing"

	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/specjson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

// newMessage returns a new message of the Command API.
//
//nolint:ireturn // the registry gives a message as an interface
func newMessage(t *testing.T, name string) proto.Message {
	t.Helper()

	kind, err := protoregistry.GlobalTypes.FindMessageByName(
		command.File_ocppapi_command_v1_command_proto.Package().Append(
			protoreflect.Name(name),
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	return kind.New().Interface()
}

// request returns the request of the action with the JSON text.
//
//nolint:ireturn // the message depends on the action
func request(t *testing.T, action, text string) proto.Message {
	t.Helper()

	message := newMessage(t, action+"Request")

	err := specjson.Unmarshal([]byte(text), message)
	if err != nil {
		t.Fatal(err)
	}

	return message
}

// sent is a request of the API and the CALL that an OCPP 1.6 station gets.
type sent struct {
	name    string
	message string
	request string
	action  string
	payload string
	omitted []string
}

// profile21 returns a charging profile of OCPP 2.1 with the fields added.
func profile21(purpose, period, more string) string {
	return `{"id":7,"stackLevel":2,"chargingProfilePurpose":"` + purpose +
		`","chargingProfileKind":"Recurring","recurrencyKind":"Daily",` +
		`"validFrom":"2026-12-29T00:00:00Z","validTo":"2026-12-30T00:00:00Z",` +
		`"chargingSchedule":[{"id":3,"duration":60,` +
		`"startSchedule":"2026-12-29T01:00:00Z","chargingRateUnit":"A",` +
		`"minChargingRate":6.1,"chargingSchedulePeriod":[` + period + `]` +
		more + `}]}`
}

const (
	period21  = `{"startPeriod":0,"limit":16.5,"numberPhases":3}`
	profile16 = `{"chargingProfileId":7,"chargingProfileKind":"Recurring",` +
		`"chargingProfilePurpose":"ChargePointMaxProfile",` +
		`"chargingSchedule":{"chargingRateUnit":"A",` +
		`"chargingSchedulePeriod":[{"limit":16.5,"numberPhases":3,` +
		`"startPeriod":0}],"duration":60,"minChargingRate":6.1,` +
		`"startSchedule":"2026-12-29T01:00:00Z"},"recurrencyKind":"Daily",` +
		`"stackLevel":2,"validFrom":"2026-12-29T00:00:00Z",` +
		`"validTo":"2026-12-30T00:00:00Z"}`
	hash = `{"hashAlgorithm":"SHA256","issuerKeyHash":"b",` +
		`"issuerNameHash":"a","serialNumber":"c"}`
	otherHash = `{"hashAlgorithm":"SHA512","issuerKeyHash":"e",` +
		`"issuerNameHash":"d","serialNumber":"f"}`
	diagnostics = `{"location":"ftp://x","retries":1,"retryInterval":5,` +
		`"startTime":"2026-12-29T00:00:00Z","stopTime":"2026-12-30T00:00:00Z"}`
	diagnosticsLog = `{"log":{"latestTimestamp":"2026-12-30T00:00:00Z",` +
		`"remoteLocation":"ftp://x"},"logType":"DiagnosticsLog","requestId":4}`
)

// calls16 has every operation of OCPP 1.6 (chapter 5) and of the Security
// Whitepaper that the CSMS starts.
//
//nolint:funlen,revive // one entry for each rule
func calls16() []sent {
	return []sent{
		{
			"reservation", "CancelReservation", `{"reservationId":0}`,
			"CancelReservation", `{"reservationId":0}`, nil,
		},
		{
			"certificate", "CertificateSigned", `{"certificateChain":"PEM"}`,
			"CertificateSigned", `{"certificateChain":"PEM"}`, nil,
		},
		{
			"certificate of the station", "CertificateSigned",
			`{"certificateChain":"PEM",` +
				`"certificateType":"ChargingStationCertificate"}`,
			"CertificateSigned", `{"certificateChain":"PEM"}`, nil,
		},
		{
			"whole station",
			"ChangeAvailability",
			`{"operationalStatus":"Inoperative"}`,
			"ChangeAvailability",
			`{"connectorId":0,"type":"Inoperative"}`,
			nil,
		},
		{
			"one EVSE", "ChangeAvailability",
			`{"evse":{"id":2,"connectorId":1},"operationalStatus":"Operative"}`,
			"ChangeAvailability", `{"connectorId":2,"type":"Operative"}`, nil,
		},
		{
			"configuration key",
			"ChangeConfiguration",
			`{"key":"HeartbeatInterval","value":"60"}`,
			"ChangeConfiguration",
			`{"key":"HeartbeatInterval","value":"60"}`,
			nil,
		},
		{"cache", "ClearCache", `{}`, "ClearCache", `{}`, nil},
		{
			"profile by id", "ClearChargingProfile", `{"chargingProfileId":7}`,
			"ClearChargingProfile", `{"id":7}`, nil,
		},
		{
			"profile by criteria", "ClearChargingProfile",
			`{"chargingProfileCriteria":{"evseId":1,"chargingProfilePurpose":` +
				`"ChargingStationMaxProfile","stackLevel":0}}`,
			"ClearChargingProfile",
			`{"chargingProfilePurpose":"ChargePointMaxProfile",` +
				`"connectorId":1,"stackLevel":0}`,
			nil,
		},
		{
			"data",
			"DataTransfer",
			`{"vendorId":"v","messageId":"m","data":"text"}`,
			"DataTransfer",
			`{"data":"text","messageId":"m","vendorId":"v"}`,
			nil,
		},
		{
			"certificate hash",
			"DeleteCertificate",
			`{"certificateHashData":` + hash + `}`,
			"DeleteCertificate",
			`{"certificateHashData":` + hash + `}`,
			nil,
		},
		{
			"composite schedule", "GetCompositeSchedule",
			`{"evseId":0,"duration":600,"chargingRateUnit":"W"}`,
			"GetCompositeSchedule",
			`{"chargingRateUnit":"W","connectorId":0,"duration":600}`, nil,
		},
		{
			"composite schedule of an EVSE", "GetCompositeSchedule",
			`{"evseId":2,"duration":600}`,
			"GetCompositeSchedule", `{"connectorId":2,"duration":600}`, nil,
		},
		{
			"values of keys", "GetConfiguration", `{"key":["A"]}`,
			"GetConfiguration", `{"key":["A"]}`, nil,
		},
		{
			"diagnostics",
			"GetDiagnostics",
			`{"location":"ftp://x","retries":1,` +
				`"startTime":"2026-12-29T00:00:00Z"}`,
			"GetDiagnostics",
			`{"location":"ftp://x","retries":1,` +
				`"startTime":"2026-12-29T00:00:00Z"}`,
			nil,
		},
		{
			"installed certificates", "GetInstalledCertificateIds",
			`{"certificateType":["CSMSRootCertificate"]}`,
			"GetInstalledCertificateIds",
			`{"certificateType":"CentralSystemRootCertificate"}`, nil,
		},
		{
			"version of the list",
			"GetLocalListVersion",
			`{}`,
			"GetLocalListVersion",
			`{}`,
			nil,
		},
		{
			"security log", "GetLog",
			`{"log":{"remoteLocation":"ftp://x",` +
				`"oldestTimestamp":"2026-12-29T00:00:00Z"},` +
				`"logType":"SecurityLog","requestId":4,"retries":1,` +
				`"retryInterval":5}`,
			"GetLog",
			`{"log":{"oldestTimestamp":"2026-12-29T00:00:00Z",` +
				`"remoteLocation":"ftp://x"},"logType":"SecurityLog",` +
				`"requestId":4,"retries":1,"retryInterval":5}`,
			nil,
		},
		{
			"root certificate", "InstallCertificate",
			`{"certificateType":"ManufacturerRootCertificate",` +
				`"certificate":"PEM"}`,
			"InstallCertificate",
			`{"certificate":"PEM",` +
				`"certificateType":"ManufacturerRootCertificate"}`, nil,
		},
		{
			"start", "RequestStartTransaction",
			`{"evseId":1,"remoteStartId":9,` +
				`"idToken":{"idToken":"04A2","type":"ISO14443"}}`,
			"RemoteStartTransaction", `{"connectorId":1,"idTag":"04A2"}`,
			[]string{"idToken.type", "remoteStartId"},
		},
		{
			"start with a profile", "RequestStartTransaction",
			`{"remoteStartId":9,"idToken":{"idToken":"A","type":"Central"},` +
				`"chargingProfile":{"id":1,"stackLevel":0,` +
				`"chargingProfilePurpose":"TxProfile",` +
				`"chargingProfileKind":"Relative","chargingSchedule":[{"id":1,` +
				`"chargingRateUnit":"A","chargingSchedulePeriod":[` +
				`{"startPeriod":0,"limit":6}]}]}}`,
			"RemoteStartTransaction",
			`{"chargingProfile":{"chargingProfileId":1,` +
				`"chargingProfileKind":"Relative",` +
				`"chargingProfilePurpose":"TxProfile","chargingSchedule":` +
				`{"chargingRateUnit":"A","chargingSchedulePeriod":[` +
				`{"limit":6,"startPeriod":0}]},"stackLevel":0},"idTag":"A"}`,
			[]string{
				"idToken.type", "remoteStartId",
				"chargingProfile.chargingSchedule[0].id",
			},
		},
		{
			"stop", "RequestStopTransaction", `{"transactionId":"-42"}`,
			"RemoteStopTransaction", `{"transactionId":-42}`, nil,
		},
		{
			"reservation of any connector", "ReserveNow",
			`{"id":5,"expiryDateTime":"2026-12-29T10:00:00Z",` +
				`"idToken":{"idToken":"A","type":"Central"},` +
				`"groupIdToken":{"idToken":"G","type":"Central"}}`,
			"ReserveNow",
			`{"connectorId":0,"expiryDate":"2026-12-29T10:00:00Z",` +
				`"idTag":"A","parentIdTag":"G","reservationId":5}`,
			[]string{"idToken.type", "groupIdToken.type"},
		},
		{
			"reservation of an EVSE", "ReserveNow",
			`{"id":5,"expiryDateTime":"2026-12-29T10:00:00Z","evseId":2,` +
				`"idToken":{"idToken":"A","type":"Central"}}`,
			"ReserveNow",
			`{"connectorId":2,"expiryDate":"2026-12-29T10:00:00Z",` +
				`"idTag":"A","reservationId":5}`,
			[]string{"idToken.type"},
		},
		{
			"Immediate",
			"Reset",
			`{"type":"Immediate"}`,
			"Reset",
			`{"type":"Soft"}`,
			nil,
		},
		{"Soft", "Reset", `{"type":"Soft"}`, "Reset", `{"type":"Soft"}`, nil},
		{"Hard", "Reset", `{"type":"Hard"}`, "Reset", `{"type":"Hard"}`, nil},
		{
			"full list",
			"SendLocalList",
			`{"versionNumber":3,"updateType":"Full","localAuthorizationList":[` +
				`{"idToken":{"idToken":"A","type":"Central"},"idTokenInfo":` +
				`{"status":"Accepted","cacheExpiryDateTime":` +
				`"2026-12-30T00:00:00Z","groupIdToken":` +
				`{"idToken":"G","type":"Central"}}},` +
				`{"idToken":{"idToken":"B","type":"Central"},` +
				`"idTokenInfo":{"status":"Unknown"}},` +
				`{"idToken":{"idToken":"C","type":"Central"}}]}`,
			"SendLocalList",
			`{"listVersion":3,"localAuthorizationList":[{"idTag":"A",` +
				`"idTagInfo":{"expiryDate":"2026-12-30T00:00:00Z",` +
				`"parentIdTag":"G","status":"Accepted"}},{"idTag":"B",` +
				`"idTagInfo":{"status":"Invalid"}},{"idTag":"C"}],` +
				`"updateType":"Full"}`,
			[]string{
				"localAuthorizationList[0].idToken.type",
				"localAuthorizationList[0].idTokenInfo.groupIdToken.type",
				"localAuthorizationList[1].idToken.type",
				"localAuthorizationList[2].idToken.type",
			},
		},
		{
			"no entries",
			"SendLocalList",
			`{"versionNumber":4,"updateType":"Differential"}`,
			"SendLocalList",
			`{"listVersion":4,"updateType":"Differential"}`,
			nil,
		},
		{
			"profile of the station", "SetChargingProfile",
			`{"evseId":0,"chargingProfile":` +
				profile21("ChargingStationMaxProfile", period21, "") + `}`,
			"SetChargingProfile",
			`{"connectorId":0,"csChargingProfiles":` + profile16 + `}`,
			[]string{"chargingProfile.chargingSchedule[0].id"},
		},
		{
			"profile of a transaction", "SetChargingProfile",
			`{"evseId":1,"chargingProfile":{"id":1,"stackLevel":0,` +
				`"chargingProfilePurpose":"TxProfile","transactionId":"12",` +
				`"chargingProfileKind":"Absolute","chargingSchedule":[{"id":1,` +
				`"chargingRateUnit":"W","chargingSchedulePeriod":[` +
				`{"startPeriod":0,"limit":6}]}]}}`,
			"SetChargingProfile",
			`{"connectorId":1,"csChargingProfiles":{"chargingProfileId":1,` +
				`"chargingProfileKind":"Absolute",` +
				`"chargingProfilePurpose":"TxProfile","chargingSchedule":` +
				`{"chargingRateUnit":"W","chargingSchedulePeriod":[` +
				`{"limit":6,"startPeriod":0}]},"stackLevel":0,` +
				`"transactionId":12}}`,
			[]string{"chargingProfile.chargingSchedule[0].id"},
		},
		{
			"meter values of an EVSE", "TriggerMessage",
			`{"requestedMessage":"MeterValues","evse":{"id":1}}`,
			"TriggerMessage",
			`{"connectorId":1,"requestedMessage":"MeterValues"}`, nil,
		},
		{
			"status of the Charge Point (section 5.17)", "TriggerMessage",
			`{"requestedMessage":"StatusNotification","evse":{"id":0}}`,
			"TriggerMessage",
			`{"connectorId":0,"requestedMessage":"StatusNotification"}`, nil,
		},
		{
			"unlock", "UnlockConnector", `{"evseId":2,"connectorId":1}`,
			"UnlockConnector", `{"connectorId":2}`, nil,
		},
		{
			"firmware", "UpdateFirmware",
			`{"requestId":8,"retries":2,"retryInterval":30,"firmware":` +
				`{"location":"ftp://x",` +
				`"retrieveDateTime":"2026-12-29T10:00:00Z"}}`,
			"UpdateFirmware",
			`{"location":"ftp://x","retries":2,` +
				`"retrieveDate":"2026-12-29T10:00:00Z","retryInterval":30}`,
			[]string{"requestId"},
		},
		{
			"signed firmware", "UpdateFirmware",
			`{"requestId":8,"firmware":{"location":"ftp://x",` +
				`"retrieveDateTime":"2026-12-29T10:00:00Z",` +
				`"installDateTime":"2026-12-29T11:00:00Z",` +
				`"signingCertificate":"PEM","signature":"S"}}`,
			"SignedUpdateFirmware",
			`{"firmware":{"installDateTime":"2026-12-29T11:00:00Z",` +
				`"location":"ftp://x",` +
				`"retrieveDateTime":"2026-12-29T10:00:00Z",` +
				`"signature":"S","signingCertificate":"PEM"},"requestId":8}`,
			nil,
		},
		{
			"diagnostics with every field", "GetDiagnostics",
			diagnostics, "GetDiagnostics", diagnostics, nil,
		},
		{
			"diagnostics log", "GetLog", diagnosticsLog,
			"GetLog", diagnosticsLog, nil,
		},
		{
			"default profile", "ClearChargingProfile",
			`{"chargingProfileCriteria":{"chargingProfilePurpose":` +
				`"TxDefaultProfile"}}`,
			"ClearChargingProfile",
			`{"chargingProfilePurpose":"TxDefaultProfile"}`, nil,
		},
		{
			"idToken of 20 characters", "RequestStartTransaction",
			`{"remoteStartId":9,"idToken":` +
				`{"idToken":"ñ2345678901234567890","type":"Central"}}`,
			"RemoteStartTransaction", `{"idTag":"ñ2345678901234567890"}`,
			[]string{"idToken.type", "remoteStartId"},
		},
		{
			"signs of HTML", "DataTransfer", `{"vendorId":"v","data":"<&>"}`,
			"DataTransfer", `{"data":"<&>","vendorId":"v"}`, nil,
		},
	}
}
