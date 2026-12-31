package translate

import "encoding/json"

// noList is the listVersion of a station that does not support the Local
// Authorization List (OCPP 1.6, section 5.10).
const noList = json.Number("-1")

// versionNumber returns the answer to GetLocalListVersion. The station that
// does not support the list says -1 in OCPP 1.6 (section 5.10), and 0 in OCPP
// 2.x (D02.FR.03).
func versionNumber(answer fields) fields {
	number := answer["listVersion"]
	if number == noList {
		number = json.Number("0")
	}

	return fields{"versionNumber": number}
}

// certificateChain returns the function for the answer to
// GetInstalledCertificateIds.req (SW 5.8). The hash data of OCPP 1.6 does not
// repeat the type that the request asked for. OCPP 2.x requires it with each
// one.
func certificateChain(asked any) func(fields) fields {
	return func(answer fields) fields {
		const name = "certificateHashData"

		certificates := as[[]any](answer[name])
		delete(answer, name)

		chains := make([]fields, len(certificates))
		for index, certificate := range certificates {
			chains[index] = fields{name: certificate, certificateType: asked}
		}

		if len(chains) >= oneItem {
			answer[name+"Chain"] = chains
		}

		return answer
	}
}

// compositeSchedule returns the answer to GetCompositeSchedule.conf (section
// 6.22) with a CompositeScheduleType. The minChargingRate of OCPP 1.6 has no
// place there. The caller sees it in the exchange. The answer has no
// startSchedule (errata v4.0, item 3.57).
func compositeSchedule(answer fields) fields {
	result := fields{status: answer[status]}

	schedule, given := answer["chargingSchedule"].(fields)
	if !given {
		return result
	}

	delete(schedule, "minChargingRate")

	for name, name16 := range map[string]string{
		evseID: connectorID, "scheduleStart": "scheduleStart",
	} {
		if value, given := answer[name16]; given {
			schedule[name] = value
		}
	}

	result["schedule"] = schedule

	return result
}
