//go:build !functional && !integration

package events_test

import (
	"fmt"

	"github.com/evcorehq/ocppapi/ocpp201/events"
	"github.com/evcorehq/ocppapi/ocpp201/messages"
	"github.com/evcorehq/ocppapi/ocpp201/types"
)

// The EVSE, connector and status of the example event.
const (
	evse      = 1
	connector = 1
	// The event arrives twice: delivery is at least once.
	deliveries = 2
	available  = types.
			ConnectorStatusEnumType_CONNECTOR_STATUS_ENUM_TYPE_AVAILABLE
)

// Delivery is at least once. A CSMS keeps the id of each event it applied,
// skips one it sees again, and passes the last id back in
// SubscribeRequest.after_event_id when it subscribes again.
func Example_atLeastOnce() {
	event := &events.Event{
		EventId:    "e-1",
		StationId:  "CS001",
		ReceivedAt: nil,
		Body: &events.Event_StatusNotification{
			StatusNotification: &messages.StatusNotificationRequest{
				Timestamp:       nil,
				ConnectorStatus: available,
				EvseId:          evse,
				ConnectorId:     connector,
				CustomData:      nil,
			},
		},
	}

	applied := map[string]bool{}

	for range deliveries {
		if applied[event.GetEventId()] {
			fmt.Println("skip", event.GetEventId())

			continue
		}

		applied[event.GetEventId()] = true

		status := event.GetStatusNotification()
		fmt.Println(event.GetStationId(), "EVSE", status.GetEvseId(),
			"connector", status.GetConnectorId(), status.GetConnectorStatus())
	}

	resume := &events.SubscribeRequest{AfterEventId: event.GetEventId()}
	fmt.Println("resume after", resume.GetAfterEventId())
	// Output:
	// CS001 EVSE 1 connector 1 CONNECTOR_STATUS_ENUM_TYPE_AVAILABLE
	// skip e-1
	// resume after e-1
}
