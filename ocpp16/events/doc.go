// Package events is the Events API of OCPP 1.6. The CSMS calls
// [EventsServiceClient.Subscribe] and gets what the Charge Points reported,
// as a stream of [Event] values, in the order the engine stored them.
//
// Each event carries the fields of the .req message that the Charge Point
// sent, as it sent them, and the answer the engine sent back where there is
// one:
//
//	Connected                       the WebSocket connection opened
//	Disconnected                    the WebSocket connection closed
//	BootNotification                OCPP 1.6, section 4.2
//	StatusNotification              OCPP 1.6, section 4.9
//	StartTransaction                OCPP 1.6, section 4.8
//	MeterValues                     OCPP 1.6, section 4.7
//	StopTransaction                 OCPP 1.6, section 4.10
//	DataTransfer                    OCPP 1.6, section 4.3
//	DiagnosticsStatusNotification   OCPP 1.6, section 4.4
//	FirmwareStatusNotification      OCPP 1.6, section 4.5
//
// The messages of the OCPP 1.6 Security Whitepaper:
//
//	SecurityEventNotification          use case A04
//	LogStatusNotification              use case N01
//	SignedFirmwareStatusNotification   use case L01
//
// When the engine refuses a CALL, no event above tells of it. This one does,
// with the Payload as the Charge Point sent it:
//
//	CallRefused   the engine answered with a CALLERROR
//
// # Delivery
//
// Delivery is at least once. A CSMS that reconnects passes the event_id of
// the last event it handled in [SubscribeRequest], and the stream starts with
// the event after it. The CSMS can see an event twice and must apply it only
// once, by its event_id.
//
// The engine serves this API; this package holds the generated code only.
// The Go code is generated from proto/ocppapi/ocpp16/events/v1/events.proto.
// Do not edit the .pb.go files: change the proto and run "make proto".
package events
