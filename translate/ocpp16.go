package translate

// The names of fields that several rules use.
const (
	evseID      = "evseId"
	connectorID = "connectorId"
	idToken     = "idToken"
	status      = "status"
	// certificateType is a field of CertificateSigned,
	// GetInstalledCertificateIds and InstallCertificate.
	certificateType = "certificateType"
)

// wholeStation is the connectorId of the Charge Point itself (section 3.8).
const wholeStation = 0

// rule moves the fields of a request of the API to the payload for an OCPP 1.6
// station. It returns the Action of OCPP 1.6.
type rule func(call *Call, request source, payload fields) string

// rules16 returns the rule of each request that OCPP 1.6 has. The number is
// the section of OCPP 1.6 with the operation, and SW is the Security
// Whitepaper. The pairs of names are those of the functional blocks of both
// versions (OCPP 2.1 Part 2, section 3.3).
func rules16() map[string]rule {
	return map[string]rule{
		"CancelReservation":    same("reservationId"), // 5.1
		"CertificateSigned":    certificateSigned,     // SW 5.1
		"ChangeAvailability":   changeAvailability,    // 5.2
		"ChangeConfiguration":  same("key", "value"),  // 5.3
		"ClearCache":           same(),                // 5.4
		"ClearChargingProfile": clearChargingProfile,  // 5.5
		"DataTransfer":         dataTransfer,          // 5.6
		"DeleteCertificate":    deleteCertificate,     // SW 5.3
		"GetCompositeSchedule": getCompositeSchedule,  // 5.7
		"GetConfiguration":     same("key"),           // 5.8
		"GetDiagnostics": same( // 5.9, 6.25
			"location", "retries", "retryInterval", "startTime", "stopTime",
		),
		"GetInstalledCertificateIds": getInstalledCertificates, // SW 5.7
		"GetLocalListVersion":        getLocalListVersion,      // 5.10
		"GetLog":                     getLog,                   // SW 5.9
		"InstallCertificate":         installCertificate,       // SW 5.11
		"RequestStartTransaction":    requestStart,             // 5.11
		"RequestStopTransaction":     requestStop,              // 5.12
		"ReserveNow":                 reserveNow,               // 5.13
		"Reset":                      reset,                    // 5.14
		"SendLocalList":              sendLocalList,            // 5.15
		"SetChargingProfile":         setChargingProfile,       // 5.16
		"TriggerMessage":             triggerMessage,           // 5.17
		"UnlockConnector":            unlockConnector,          // 5.18
		"UpdateFirmware":             updateFirmware,           // 5.19
	}
}

// toOCPP16 returns the payload for an OCPP 1.6 station, and sets the Action.
func (c *Call) toOCPP16(request fields) (fields, error) {
	apply, known := rules16()[c.Action]
	if !known {
		return nil, c.noAction()
	}

	shared := &state{err: nil, omitted: nil}
	from := source{path: "", values: request, state: shared}
	payload := fields{}

	c.Action = apply(c, from, payload)
	from.done()

	c.Omitted = shared.omitted

	return payload, shared.err
}

// same is the rule of a message with the same name and the same fields.
func same(names ...string) rule {
	return func(call *Call, request source, payload fields) string {
		request.keep(payload, names...)

		return call.Action
	}
}

// certificateSigned: CertificateSigned.req (SW 5.1) is for the certificate of
// the Charge Point only, so it has no type.
func certificateSigned(call *Call, request source, payload fields) string {
	request.keep(payload, "certificateChain")
	request.choose(fields{}, certificateType, certificateType,
		map[string]string{"ChargingStationCertificate": ""})

	return call.Action
}

// changeAvailability: connectorId 0 is the Charge Point and all its connectors
// (section 6.7). OCPP 2.x says that with no evse (OCPP 2.1, Messages, section
// 1.8).
func changeAvailability(call *Call, request source, payload fields) string {
	request.need("operationalStatus")

	payload[connectorID] = wholeStation

	request.evse(payload, firstEVSE)
	// AvailabilityType (section 7.4).
	request.choose(payload, "operationalStatus", "type",
		equal("Inoperative", "Operative"))

	return call.Action
}

// clearChargingProfile: ClearChargingProfile.req (section 6.13).
func clearChargingProfile(call *Call, request source, payload fields) string {
	request.rename(payload, "chargingProfileId", "id")

	criteria, given := request.object("chargingProfileCriteria")
	if given {
		criteria.rename(payload, evseID, connectorID)
		criteria.keep(payload, "stackLevel")
		criteria.purpose(payload)
		criteria.done()
	}

	return call.Action
}

// dataTransfer: data is a text in OCPP 1.6 (section 6.15), and any JSON value
// in OCPP 2.x.
func dataTransfer(call *Call, request source, payload fields) string {
	const data = "data"

	value, given := request.values[data]
	if _, isText := value.(string); given && !isText {
		request.fail(data, errText)
	}

	request.keep(payload, "vendorId", "messageId", data)

	return call.Action
}

// deleteCertificate: DeleteCertificate.req (SW 5.3).
func deleteCertificate(call *Call, request source, payload fields) string {
	const name = "certificateHashData"

	request.need(name)

	hash, _ := request.object(name)
	moved := fields{}

	hash.need("hashAlgorithm")
	hash.keep(moved,
		"hashAlgorithm", "issuerNameHash", "issuerKeyHash", "serialNumber")
	hash.done()

	payload[name] = moved

	return call.Action
}

// getCompositeSchedule: GetCompositeSchedule.req (section 6.21).
func getCompositeSchedule(call *Call, request source, payload fields) string {
	request.rename(payload, evseID, connectorID)
	request.keep(payload, "duration", "chargingRateUnit")

	call.answer = compositeSchedule

	return call.Action
}

// rootCertificates are the values of CertificateUseEnumType (SW 6.4).
func rootCertificates() map[string]string {
	return map[string]string{
		"CSMSRootCertificate":         "CentralSystemRootCertificate",
		"ManufacturerRootCertificate": "ManufacturerRootCertificate",
	}
}

// getInstalledCertificates: GetInstalledCertificateIds.req (SW 5.7) has one
// required type. In OCPP 2.x it is a list, and no list asks for every type.
func getInstalledCertificates(
	call *Call,
	request source,
	payload fields,
) string {
	request.need(certificateType)

	types := as[[]any](request.take(certificateType))
	if len(types) != oneItem {
		request.fail(certificateType, errOneItem)

		return call.Action
	}

	const first = certificateType + "[0]"

	asked := types[firstItem]
	request.values[first] = asked
	request.choose(payload, first, certificateType, rootCertificates())

	call.answer = certificateChain(asked)

	return call.Action
}

// getLocalListVersion: GetLocalListVersion.req (section 6.27) has no field.
func getLocalListVersion(call *Call, _ source, _ fields) string {
	call.answer = versionNumber

	return call.Action
}

// getLog: GetLog.req (SW 5.9). GetDiagnostics (section 5.9) is another message,
// with another report, so it never stands in for GetLog.
func getLog(call *Call, request source, payload fields) string {
	request.need("log", "logType")
	request.keep(payload, "requestId", "retries", "retryInterval")
	// LogEnumType (SW 6.13).
	request.choose(payload, "logType", "logType",
		equal("DiagnosticsLog", "SecurityLog"))

	log, _ := request.object("log")
	moved := fields{}

	log.keep(moved, "remoteLocation", "oldestTimestamp", "latestTimestamp")
	log.done()

	payload["log"] = moved

	return call.Action
}

// installCertificate: InstallCertificate.req (SW 5.11).
func installCertificate(call *Call, request source, payload fields) string {
	request.need(certificateType)
	request.keep(payload, "certificate")
	request.choose(
		payload, certificateType, certificateType, rootCertificates(),
	)

	return call.Action
}

// requestStart: RemoteStartTransaction.req (section 6.33). It has no id of the
// request, so remoteStartId is not sent.
func requestStart(_ *Call, request source, payload fields) string {
	request.need(idToken)
	request.identifier(payload, idToken, "idTag")
	request.omit("remoteStartId")
	request.rename(payload, evseID, connectorID)
	request.profile(payload, "chargingProfile")

	return "RemoteStartTransaction"
}

// requestStop: RemoteStopTransaction.req (section 6.35).
func requestStop(_ *Call, request source, payload fields) string {
	request.integer(payload, "transactionId")

	return "RemoteStopTransaction"
}

// reserveNow: ReserveNow.req (section 6.37). With connectorId 0 the reservation
// is for no specific connector, which OCPP 2.x says with no evseId.
func reserveNow(call *Call, request source, payload fields) string {
	request.need(idToken, "expiryDateTime")

	payload[connectorID] = wholeStation

	request.rename(payload, evseID, connectorID)
	request.rename(payload, "id", "reservationId")
	request.rename(payload, "expiryDateTime", "expiryDate")
	request.identifier(payload, idToken, "idTag")
	request.identifier(payload, "groupIdToken", "parentIdTag")

	return call.Action
}

// reset: Reset.req (section 6.39) with a ResetType (section 7.42).
//
// Immediate is not of OCPP 1.6. It is another name of Soft here, because both
// stop the transactions and then restart (OCPP 1.6, section 5.14; OCPP 2.1, use
// case B12). OnIdle waits for the transactions, so it has no equal.
func reset(call *Call, request source, payload fields) string {
	const kind = "type"

	request.need(kind)
	request.choose(payload, kind, kind, map[string]string{
		"Soft": "Soft", "Hard": "Hard", "Immediate": "Soft",
	})

	return call.Action
}

// sendLocalList: SendLocalList.req (section 6.41), with a list of
// AuthorizationData (section 7.1).
func sendLocalList(call *Call, request source, payload fields) string {
	const list = "localAuthorizationList"

	request.need("updateType")
	request.rename(payload, "versionNumber", "listVersion")
	request.keep(payload, "updateType")

	items := request.list(list)
	entries := make([]fields, len(items))

	for index, entry := range items {
		moved := fields{}

		entry.need(idToken)
		entry.identifier(moved, idToken, "idTag")
		entry.idTagInfo(moved)
		entry.done()

		entries[index] = moved
	}

	if len(items) >= oneItem {
		payload[list] = entries
	}

	return call.Action
}

// idTagInfo moves an IdTokenInfoType to an IdTagInfo (section 7.27).
func (s source) idTagInfo(target fields) {
	info, given := s.object("idTokenInfo")
	if !given {
		return
	}

	// AuthorizationStatus (section 7.2). "Identifier is unknown" is the text
	// of Invalid there, and of Unknown in OCPP 2.x.
	statuses := equal(
		"Accepted", "Blocked", "Expired", "Invalid", "ConcurrentTx",
	)
	statuses["Unknown"] = "Invalid"

	moved := fields{}

	info.need(status)
	info.choose(moved, status, status, statuses)
	info.rename(moved, "cacheExpiryDateTime", "expiryDate")
	info.identifier(moved, "groupIdToken", "parentIdTag")
	info.done()

	target["idTagInfo"] = moved
}

// setChargingProfile: SetChargingProfile.req (section 6.43).
func setChargingProfile(call *Call, request source, payload fields) string {
	request.need("chargingProfile")
	request.rename(payload, evseID, connectorID)
	request.profile(payload, "csChargingProfiles")

	return call.Action
}

// triggerMessage: TriggerMessage.req (section 6.51), or
// ExtendedTriggerMessage.req (SW 5.5) for the three messages of the Security
// Whitepaper that TriggerMessage cannot ask for.
func triggerMessage(call *Call, request source, payload fields) string {
	const trigger = "requestedMessage"

	request.need(trigger)

	// MessageTriggerEnumType (SW 6.16). FirmwareStatusNotification asks for a
	// SignedFirmwareStatusNotification.req there.
	extended := map[string]string{
		"LogStatusNotification":            "LogStatusNotification",
		"SignChargingStationCertificate":   "SignChargePointCertificate",
		"SignedFirmwareStatusNotification": "FirmwareStatusNotification",
	}
	// MessageTrigger (section 7.32).
	core := equal(
		"BootNotification", "DiagnosticsStatusNotification",
		"FirmwareStatusNotification", "Heartbeat", "MeterValues",
		"StatusNotification",
	)

	action, values := call.Action, core

	message := as[string](request.values[trigger])
	if extended[message] != "" {
		action, values = "ExtendedTriggerMessage", extended
	}

	request.choose(payload, trigger, trigger, values)

	lowest := int64(firstEVSE)
	if message == "StatusNotification" {
		// "A request for a statusNotification for connectorId 0 is a request
		// for the status of the Charge Point" (section 5.17).
		lowest = wholeStation
	}

	request.evse(payload, lowest)

	return action
}

// unlockConnector: UnlockConnector.req (section 6.53).
func unlockConnector(call *Call, request source, payload fields) string {
	request.onlyConnector()
	request.rename(payload, evseID, connectorID)

	return call.Action
}

// updateFirmware: SignedUpdateFirmware.req (SW 5.21) for a firmware with a
// signature, and UpdateFirmware.req (section 6.55) for one without. The second
// has no requestId, so it is not sent.
func updateFirmware(call *Call, request source, payload fields) string {
	const (
		certificate = "signingCertificate"
		signature   = "signature"
		name        = "firmware"
	)

	request.need(name)
	request.keep(payload, "retries", "retryInterval")

	firmware, _ := request.object(name)
	firmware.need("retrieveDateTime")

	defer firmware.done()

	if firmware.values[certificate] == nil &&
		firmware.values[signature] == nil {
		request.omit("requestId")
		firmware.keep(payload, "location")
		firmware.rename(payload, "retrieveDateTime", "retrieveDate")

		return call.Action
	}

	moved := fields{}

	request.keep(payload, "requestId")
	// FirmwareType requires both (SW 6.9).
	firmware.need(certificate, signature)
	firmware.keep(moved, "location", "retrieveDateTime", "installDateTime",
		certificate, signature)

	payload[name] = moved

	return "SignedUpdateFirmware"
}

// equal returns values that both versions have.
func equal(values ...string) map[string]string {
	result := make(map[string]string, len(values))
	for _, value := range values {
		result[value] = value
	}

	return result
}
