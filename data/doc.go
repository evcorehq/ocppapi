// Package data is the Data API. The CSMS calls it to read the protocol state
// that the charging stations reported and the engine stored:
//
//	GetState           the last boot, the last status of each connector and the
//	                   newest meter values
//	GetTransaction     one transaction, with all that the station reported
//	ListTransactions   the transactions of a station, the newest first
//	ListVariables      the device model of a station (use case B07 of OCPP 2.x)
//
// The engine does not translate a report. The state and the transactions have
// the names and the fields of the OCPP version in which the station reported
// them:
//
//	[github.com/evcorehq/ocppapi/ocpp16/data]    OCPP 1.6
//	[github.com/evcorehq/ocppapi/ocpp201/data]   OCPP 2.0.1
//	[github.com/evcorehq/ocppapi/ocpp21/data]    OCPP 2.1
//
// The API changes nothing and sends nothing to a station. To follow the
// changes as they happen, use the Events API.
//
// # Times
//
// RFC 3339 allows the year 0000, and a station without a clock can send it. A
// google.protobuf.Timestamp starts at 0001-01-01T00:00:00Z, so an earlier time
// is that one here.
//
// The engine serves this API; this package holds the generated code only.
// The Go code is generated from proto/ocppapi/data/v1/data.proto. Do not edit
// the .pb.go files: change the proto and run "make proto".
package data
