// Package data is the Data API of OCPP 1.6. The CSMS calls it to read the
// protocol state that the Charge Points reported and the engine stored:
//
//	GetChargePoint     the last BootNotification (OCPP 1.6, section 4.2) and,
//	                   for each connector, the last StatusNotification
//	                   (section 4.9) and meter value (section 4.7)
//	GetTransaction     one transaction (section 3.5), with its meter values
//	ListTransactions   the transactions of a Charge Point, the newest first
//
// The API changes nothing and sends nothing to a Charge Point. To follow the
// changes as they happen, use the Events API.
//
// The engine serves this API; this package holds the generated code only.
// The Go code is generated from proto/ocppapi/ocpp16/data/v1/data.proto. Do
// not edit the .pb.go files: change the proto and run "make proto".
package data
