//go:build !unit && !integration

package ocpp21_test

import (
	"testing"

	"github.com/evcorehq/ocppapi/internal/testutil"
	"github.com/evcorehq/ocppapi/ocpp21/decider"
	"github.com/evcorehq/ocppapi/ocpp21/events"
	"github.com/evcorehq/ocppapi/ocpp21/messages"
)

// Each message that a Charging Station starts, and its answer, has the fields
// of its JSON schema, and none is missing (Part 3).
func TestMessages(t *testing.T) {
	t.Parallel()

	testutil.CheckMessages(t, "../internal/schemas/ocpp21/",
		messages.File_ocppapi_ocpp21_messages_v1_messages_proto)
}

// Every request of the Decider API names the Charging Station in field 1,
// station_id (Part 4, section 3.1.1).
func TestRequests_stationID(t *testing.T) {
	t.Parallel()

	testutil.CheckStationID(t,
		decider.File_ocppapi_ocpp21_decider_v1_decider_proto)
}

// The CSMS learns of every message that a Charging Station starts from the
// Events API, except the ones that report nothing: Heartbeat, and the ones that
// only ask the Decider.
func TestEvent_bodies(t *testing.T) {
	t.Parallel()

	testutil.CheckEvents(t,
		new(events.Event).ProtoReflect().Descriptor(),
		messages.File_ocppapi_ocpp21_messages_v1_messages_proto,
		[]string{
			"Authorize", "Get15118EVCertificate", "GetCertificateStatus",
			"Heartbeat", "PullDynamicScheduleUpdate", "SignCertificate",
			"VatNumberValidation",
		})
}
