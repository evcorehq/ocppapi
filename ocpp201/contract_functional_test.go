//go:build !unit && !integration

package ocpp201_test

import (
	"testing"

	"github.com/evcorehq/ocppapi/internal/testutil"
	"github.com/evcorehq/ocppapi/ocpp201/decider"
	"github.com/evcorehq/ocppapi/ocpp201/events"
	"github.com/evcorehq/ocppapi/ocpp201/messages"
)

// Each message that a Charging Station starts, and its answer, has the fields
// of its JSON schema, and none is missing (Part 3).
func TestMessages(t *testing.T) {
	t.Parallel()

	testutil.CheckMessages(t, "../internal/schemas/ocpp201/",
		messages.File_ocppapi_ocpp201_messages_v1_messages_proto)
}

// The Decider API asks the CSMS for the answers that need a decision, with the
// messages of the spec.
func TestDeciderService(t *testing.T) {
	t.Parallel()

	testutil.CheckDecider(t, "../internal/schemas/ocpp201/",
		decider.File_ocppapi_ocpp201_decider_v1_decider_proto,
		messages.File_ocppapi_ocpp201_messages_v1_messages_proto,
		[]string{
			"Authorize",
			"BootNotification",
			"DataTransfer",
			"Get15118EVCertificate",
			"GetCertificateStatus",
			"NotifyEVChargingNeeds",
			"NotifyEVChargingSchedule",
			"SignCertificate",
			"TransactionEvent",
		})
}

// The CSMS learns of every message that a Charging Station starts from the
// Events API, except the ones that report nothing: Heartbeat, and the ones that
// only ask the Decider.
func TestEvent_bodies(t *testing.T) {
	t.Parallel()

	testutil.CheckEvents(t,
		new(events.Event).ProtoReflect().Descriptor(),
		messages.File_ocppapi_ocpp201_messages_v1_messages_proto,
		[]string{
			"Authorize", "Get15118EVCertificate", "GetCertificateStatus",
			"Heartbeat", "SignCertificate",
		})
}
