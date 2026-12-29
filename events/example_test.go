//go:build !functional && !integration

package events_test

import (
	"fmt"

	"github.com/evcorehq/ocppapi/events"
	events16 "github.com/evcorehq/ocppapi/ocpp16/events"
	events21 "github.com/evcorehq/ocppapi/ocpp21/events"
	"github.com/evcorehq/ocppapi/ocpp21/messages"
)

// Delivery is at least once. A CSMS keeps the id of each event it applied,
// skips one it sees again, and passes the last id back in
// SubscribeRequest.after_event_id when it subscribes again.
func Example_atLeastOnce() {
	event := new(events.Event)
	event.EventId = "e-1"
	event.StationId = "CS001"
	event.Body = &events.Event_Ocpp21{Ocpp21: new(events21.Event)}

	applied := map[string]bool{}

	// The event arrives twice.
	for _, received := range []*events.Event{event, event} {
		if applied[received.GetEventId()] {
			fmt.Println("skip", received.GetEventId())

			continue
		}

		applied[received.GetEventId()] = true

		fmt.Println("apply", received.GetEventId())
	}

	resume := &events.SubscribeRequest{AfterEventId: event.GetEventId()}
	fmt.Println("resume after", resume.GetAfterEventId())
	// Output:
	// apply e-1
	// skip e-1
	// resume after e-1
}

// An event has the form of the OCPP version that the station speaks.
func Example_versions() {
	const first, second = 1, 2

	old := new(events16.StatusNotification)
	old.ConnectorId = first

	recent := new(messages.StatusNotificationRequest)
	recent.EvseId = first
	recent.ConnectorId = second

	event16 := new(events.Event)
	event16.Body = &events.Event_Ocpp16{Ocpp16: &events16.Event{
		Body: &events16.Event_StatusNotification{StatusNotification: old},
	}}

	event21 := new(events.Event)
	event21.Body = &events.Event_Ocpp21{Ocpp21: &events21.Event{
		Body: &events21.Event_StatusNotification{StatusNotification: recent},
	}}

	for _, event := range []*events.Event{event16, event21} {
		switch body := event.GetBody().(type) {
		case *events.Event_Ocpp16:
			status := body.Ocpp16.GetStatusNotification()
			fmt.Println("OCPP 1.6: connector", status.GetConnectorId())
		case *events.Event_Ocpp21:
			status := body.Ocpp21.GetStatusNotification()
			fmt.Println("OCPP 2.1: EVSE", status.GetEvseId(),
				"connector", status.GetConnectorId())
		default:
			fmt.Println("another version")
		}
	}
	// Output:
	// OCPP 1.6: connector 1
	// OCPP 2.1: EVSE 1 connector 2
}
