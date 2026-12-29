// Package data holds the state that the Charge Points of OCPP 1.6 reported. The
// Data API, [github.com/evcorehq/ocppapi/data], returns it:
//
//	[ChargePoint]   the last BootNotification (OCPP 1.6, section 4.2) and, for
//	                each connector, the last StatusNotification (section 4.9)
//	                and meter value (section 4.7)
//	[Transaction]   one transaction (section 3.6), with its meter values
//
// This package holds the generated code only.
// The Go code is generated from proto/ocppapi/ocpp16/data/v1/data.proto. Do
// not edit the .pb.go files: change the proto and run "make proto".
package data
