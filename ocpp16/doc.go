// Package ocpp16 groups what the APIs say in the form of OCPP 1.6:
//
//   - [github.com/evcorehq/ocppapi/ocpp16/events], the events of a station
//   - [github.com/evcorehq/ocppapi/ocpp16/data], its state and transactions
//   - [github.com/evcorehq/ocppapi/ocpp16/decider], the Decider API of the
//     version
//
// The datatypes are in [github.com/evcorehq/ocppapi/ocpp16/types].
//
// The services that send a command and read a report are the same for every
// version: [github.com/evcorehq/ocppapi/command],
// [github.com/evcorehq/ocppapi/events] and [github.com/evcorehq/ocppapi/data].
//
// The types use the message and field names of the OCPP 1.6 spec. They share no
// type with the other OCPP versions.
//
// This package holds no code. Its tests check the shape of the types against
// the spec.
package ocpp16
