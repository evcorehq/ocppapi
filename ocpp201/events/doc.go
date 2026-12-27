// Package events is the Events API of OCPP 2.0.1. The CSMS calls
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
//	ClearedChargingLimit             use case K13
//	NotifyChargingLimit              use cases K12 and K14
//	ReportChargingProfiles           use case K09
//	NotifyEVChargingNeeds            use cases K15 and K17, with the answer
//	NotifyEVChargingSchedule         use cases K15 to K17, with the answer
//
// When the engine refuses a CALL, no event above tells of it. This one does,
// with the payload as the Charging Station sent it:
//
//	CallRefused                      the engine answered with a CALLERROR
//
// # Delivery
//
// Delivery is at least once. A CSMS that reconnects passes the event_id of
// the last event it handled in [SubscribeRequest], and the stream starts with
// the event after it. The CSMS can see an event twice and must apply it only
// once, by its event_id.
//
// The engine serves this API; this package holds the generated code only.
// The Go code is generated from proto/ocppapi/ocpp201/events/v1/events.proto.
// Do not edit the .pb.go files: change the proto and run "make proto".
package events
