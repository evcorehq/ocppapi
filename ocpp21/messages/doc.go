// Package messages holds the messages of OCPP 2.1 that a Charging Station
// starts, with their answers (Edition 2, Part 2, Messages), such as
// [BootNotificationRequest] and [TransactionEventRequest]. The Data, Decider
// and Events APIs share them.
//
// The messages that the CSMS starts are in
// [github.com/evcorehq/ocppapi/ocpp21/command], and the datatypes are in
// [github.com/evcorehq/ocppapi/ocpp21/types].
//
// The Go code in this package is generated from
// proto/ocppapi/ocpp21/messages/v1/messages.proto. Do not edit the .pb.go
// file: change the proto and run "make proto".
package messages
