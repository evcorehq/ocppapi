// Package data is the Data API of OCPP 2.0.1. The CSMS calls it to read the
// protocol state that the Charging Stations reported and the engine stored:
//
//	GetChargingStation   the last BootNotificationRequest, the last
//	                     StatusNotificationRequest of each connector and the
//	                     newest MeterValuesRequest of each EVSE
//	GetTransaction       one transaction (functional block E), with its events
//	ListTransactions     its transactions, the newest first
//	ListVariables        the device model of a Charging Station (use case B07)
//
// The API changes nothing and sends nothing to a Charging Station. To follow
// the changes as they happen, use the Events API.
//
// The engine serves this API; this package holds the generated code only.
// The Go code is generated from proto/ocppapi/ocpp201/data/v1/data.proto. Do
// not edit the .pb.go files: change the proto and run "make proto".
package data
