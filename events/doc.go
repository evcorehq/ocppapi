// Package events is the Events API. The CSMS calls
// [EventsServiceClient.Subscribe] and gets what the charging stations of every
// OCPP version reported, as a stream of [Event] values, in the order the
// engine stored them.
//
// The engine does not translate a report. The body of an event has the names
// and the fields of the OCPP version that the station speaks:
//
//	[github.com/evcorehq/ocppapi/ocpp16/events]    OCPP 1.6
//	[github.com/evcorehq/ocppapi/ocpp201/events]   OCPP 2.0.1
//	[github.com/evcorehq/ocppapi/ocpp21/events]    OCPP 2.1
//
// # Delivery
//
// Delivery is at least once. A CSMS that reconnects passes the event_id of the
// last event it handled in [SubscribeRequest], and the stream starts with the
// event after it. The CSMS can see an event twice and must apply it only once,
// by its event_id.
//
// # Times
//
// RFC 3339 allows the year 0000, and a station without a clock can send it. A
// google.protobuf.Timestamp starts at 0001-01-01T00:00:00Z, so an earlier time
// is that one here.
//
// The engine serves this API; this package holds the generated code only.
// The Go code is generated from proto/ocppapi/events/v1/events.proto. Do not
// edit the .pb.go files: change the proto and run "make proto".
package events
