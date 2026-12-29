// Package ocpp21 groups what the APIs say in the form of OCPP 2.1:
//
//   - [github.com/evcorehq/ocppapi/ocpp21/events], the events of a station
//   - [github.com/evcorehq/ocppapi/ocpp21/data], its state and transactions
//   - [github.com/evcorehq/ocppapi/ocpp21/decider], the Decider API of the
//     version
//
// The messages that a Charging Station starts are in
// [github.com/evcorehq/ocppapi/ocpp21/messages].
// The datatypes are in [github.com/evcorehq/ocppapi/ocpp21/types]. The
// Command API uses these datatypes for every version.
//
// The services that send a command and read a report are the same for every
// version: [github.com/evcorehq/ocppapi/command],
// [github.com/evcorehq/ocppapi/events] and [github.com/evcorehq/ocppapi/data].
//
// The types use the message and field names of the OCPP 2.1 spec.
//
// This package holds no code. Its tests check the shape of the types against
// the JSON schemas of the spec (Part 3).
package ocpp21
