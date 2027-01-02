//go:build !functional && !integration

package specjson_test

import (
	"fmt"
	"testing"

	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/ocpp21/types"
	"github.com/evcorehq/ocppapi/specjson"
)

// scheduled is a SetChargingProfileRequest. It needs the startSchedule, and the
// JSON of more fields of the chargingSchedule.
const scheduled = `{"evseId":1,"chargingProfile":{"id":1,"stackLevel":0,` +
	`"chargingProfilePurpose":"TxDefaultProfile",` +
	`"chargingProfileKind":"Absolute",` +
	`"validFrom":"2026-07-01T00:00:00+02:00",` +
	`"chargingSchedule":[{"id":1,"chargingRateUnit":"W",` +
	`"startSchedule":"%s"%s,` +
	`"chargingSchedulePeriod":[{"startPeriod":0,"limit":1000}]}]}}`

// A startSchedule with useLocalTime is a local time: "disregard time zone
// offset in dateTime fields of ChargingScheduleType" (OCPP 2.1 Part 2,
// Datatypes, section 2.19). So its hour stays, and validFrom is a moment.
func TestUnmarshal_localTime(t *testing.T) {
	t.Parallel()

	const (
		// utc is 2026-07-25T08:00:00Z, and local is two hours later.
		utc   = 1784966400
		local = utc + 2*60*60
	)

	for more, want := range map[string]int64{
		`,"useLocalTime":true`:  local,
		`,"useLocalTime":false`: utc,
		"":                      utc,
	} {
		for _, schedule := range readScheduled(t, more) {
			got := schedule.GetStartSchedule().GetSeconds()
			if got != want {
				t.Errorf("%s: got %d, want %d", more, got, want)
			}
		}
	}
}

// readScheduled returns the schedules of scheduled, which start at 10:00 two
// hours east of UTC. It checks that validFrom is still that moment.
func readScheduled(
	t *testing.T, more string,
) []*types.ChargingScheduleType {
	t.Helper()

	const (
		// validFrom is 2026-06-30T22:00:00Z.
		validFrom = 1782856800
		count     = 1
	)

	request := new(command.SetChargingProfileRequest)

	err := specjson.Unmarshal(fmt.Appendf(
		nil, scheduled, "2026-07-25T10:00:00+02:00", more,
	), request)
	if err != nil {
		t.Fatalf("%s: %v", more, err)
	}

	profile := request.GetChargingProfile()

	got := profile.GetValidFrom().GetSeconds()
	if got != validFrom {
		t.Errorf("%s: validFrom: got %d, want %d", more, got, validFrom)
	}

	schedules := profile.GetChargingSchedule()
	if len(schedules) != count {
		t.Fatalf("%s: got %d schedules, want %d", more, len(schedules), count)
	}

	return schedules
}

// A local time must have the form of a dateTime too.
func TestUnmarshal_wrongLocalTime(t *testing.T) {
	t.Parallel()

	for _, start := range []string{
		"2026-07-25T10:00:00+25:00", "2026-07-25T10:00:00",
		"2026-07-32T10:00:00+02:00", "10:00:00Z",
	} {
		checkRefused(t, new(command.SetChargingProfileRequest),
			fmt.Sprintf(scheduled, start, `,"useLocalTime":true`),
			"chargingProfile.chargingSchedule[0].startSchedule")
	}
}
