// Package ocpp201 groups what the APIs say in the form of OCPP 2.0.1:
//
//   - [github.com/evcorehq/ocppapi/ocpp201/events], the events of a station
//   - [github.com/evcorehq/ocppapi/ocpp201/data], its state and transactions
//   - [github.com/evcorehq/ocppapi/ocpp201/decider], the Decider API of the
//     version
//
// The messages that a Charging Station starts are in
// [github.com/evcorehq/ocppapi/ocpp201/messages].
// The datatypes are in [github.com/evcorehq/ocppapi/ocpp201/types].
//
// The services that send a command and read a report are the same for every
// version: [github.com/evcorehq/ocppapi/command],
// [github.com/evcorehq/ocppapi/events] and [github.com/evcorehq/ocppapi/data].
//
// The types use the message and field names of the OCPP 2.0.1 spec. They share
// no type with the other OCPP versions.
//
// This package holds no code. Its tests check the shape of the types against
// the JSON schemas of the spec (Part 3).
package ocpp201
