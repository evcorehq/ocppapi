// Package data holds the state that the Charging Stations of OCPP 2.0.1
// reported. The Data API, [github.com/evcorehq/ocppapi/data], returns it:
//
//	[ChargingStation]   the last BootNotificationRequest, the last
//	                    StatusNotificationRequest of each connector and the
//	                    newest MeterValuesRequest of each EVSE
//	[Transaction]       one transaction (functional block E), with its events
//
// This package holds the generated code only.
// The Go code is generated from proto/ocppapi/ocpp201/data/v1/data.proto. Do
// not edit the .pb.go files: change the proto and run "make proto".
package data
