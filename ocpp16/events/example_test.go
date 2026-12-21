//go:build !functional && !integration

package events_test

import (
	"fmt"

	"github.com/evcorehq/ocppapi/ocpp16/events"
	"github.com/evcorehq/ocppapi/ocpp16/types"
)

// The connector, error code and status of the example event.
const (
	connector = 1
	// The event arrives twice: delivery is at least once.
	deliveries = 2
	noError    = types.ChargePointErrorCode_CHARGE_POINT_ERROR_CODE_NO_ERROR
	preparing  = types.ChargePointStatus_CHARGE_POINT_STATUS_PREPARING
)

// Delivery is at least once. A CSMS keeps the id of each event it applied,
// skips one it sees again, and passes the last id back in
// SubscribeRequest.after_event_id when it subscribes again.
func Example_atLeastOnce() {
	event := &events.Event{
		EventId:    "e-1",
		StationId:  "CP001",
		ReceivedAt: nil,
		Body: &events.Event_StatusNotification{
			StatusNotification: &events.StatusNotification{
				ConnectorId:     connector,
				ErrorCode:       noError,
				Info:            nil,
				Status:          preparing,
				Timestamp:       nil,
				VendorId:        nil,
				VendorErrorCode: nil,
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
		fmt.Println(event.GetStationId(), "connector",
			status.GetConnectorId(), status.GetStatus())
	}

	resume := &events.SubscribeRequest{AfterEventId: event.GetEventId()}
	fmt.Println("resume after", resume.GetAfterEventId())
	// Output:
	// CP001 connector 1 CHARGE_POINT_STATUS_PREPARING
	// skip e-1
	// resume after e-1
}
