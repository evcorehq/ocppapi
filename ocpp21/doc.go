// Package ocpp21 groups the APIs of OCPP 2.1: the Command, Events, Data
// and Decider APIs. Each is its own package:
// [github.com/evcorehq/ocppapi/ocpp21/command],
// [github.com/evcorehq/ocppapi/ocpp21/events],
// [github.com/evcorehq/ocppapi/ocpp21/data],
// [github.com/evcorehq/ocppapi/ocpp21/decider]. The messages that a Charging
// Station starts are in [github.com/evcorehq/ocppapi/ocpp21/messages], and the
// datatypes are in [github.com/evcorehq/ocppapi/ocpp21/types].
//
// The APIs of OCPP 2.1 use the message and field names of the OCPP 2.1
// spec. They share no type with the other OCPP versions. Today they
// cover the messages that OCPP 2.0.1 uses in Core and Advanced Security, with
// the fields that OCPP 2.1 adds.
//
// This package holds no code. Its tests check the shape of the APIs against
// the JSON schemas of the spec (Part 3).
package ocpp21
