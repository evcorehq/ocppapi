// Package events is the Events API of OCPP 2.1. The CSMS calls
// [EventsServiceClient.Subscribe] and gets what the Charging Stations
// reported, as a stream of [Event] values, in the order the engine stored
// them.
//
// Each event carries the request that the Charging Station sent, and the
// answer the engine sent back where the answer says something:
//
//	Connected, Disconnected          the WebSocket connection opened, closed
//	BootNotification                 use cases B01 to B03, with the answer
//	DataTransfer                     use case P02, with the answer
//	TransactionEvent                 functional block E, with the answer
//	FirmwareStatusNotification       use cases L01 and L02
//	LogStatusNotification            use case N01
//	MeterValues                      functional block J
//	NotifyCustomerInformation        use cases N09 and N10
//	NotifyDisplayMessages            use cases O03 and O04
//	NotifyEvent                      use cases N07 and N08
//	NotifyMonitoringReport           use case N02
//	NotifyReport                     use cases B07 and B08
//	ReservationStatusUpdate          functional block H
//	SecurityEventNotification        use case A04
//	StatusNotification               use case G01
//	BatterySwap                      use cases S01 to S03
//	ClearedChargingLimit             use case K13
//	ClosePeriodicEventStream         use case N13
//	NotifyChargingLimit              use cases K12 and K14
//	NotifyDERAlarm                   use case R05
//	NotifyDERStartStop               use case R04
//	NotifyEVChargingNeeds            use cases K15 and K17 to K19, with the answer
//	NotifyEVChargingSchedule         use cases K15 to K19, with the answer
//	NotifyPeriodicEventStream        use case N11, the data of a stream
//	NotifyPriorityCharging           use case K21
//	NotifySettlement                 use case C21, with the answer
//	OpenPeriodicEventStream          use case N11, with the answer
//	ReportChargingProfiles           use case K09
//	ReportDERControl                 use case R04
//
// When the engine refuses a CALL, no event above tells of it. This one does,
// with the payload as the Charging Station sent it:
//
//	CallRefused                      the engine answered with a CALLERROR
//
// NotifyPeriodicEventStream is a SEND message, so it has no answer (Part 4,
// section 4.2.4).
//
// # Delivery
//
// Delivery is at least once. A CSMS that reconnects passes the event_id of
// the last event it handled in [SubscribeRequest], and the stream starts with
// the event after it. The CSMS can see an event twice and must apply it only
// once, by its event_id.
//
// The engine serves this API; this package holds the generated code only.
// The Go code is generated from proto/ocppapi/ocpp21/events/v1/events.proto.
// Do not edit the .pb.go files: change the proto and run "make proto".
package events
