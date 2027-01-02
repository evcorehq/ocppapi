// Package specjson writes the messages of the APIs as the JSON of the OCPP
// spec, and reads that JSON.
//
// The protos have the names of the spec, and two options say the rest:
// spec_value is the spec value of an enumeration value, and encoding marks a
// string that holds a decimal or a JSON value. So one pair of functions
// converts every message:
//
//   - An enumeration value is the value of the spec: "OnIdle", not
//     "RESET_ENUM_TYPE_ON_IDLE".
//   - A decimal is a number, with the digits of the caller.
//   - A CustomDataType and an anyType are JSON values.
//   - A dateTime is an RFC 3339 text, and a Timestamp is its moment in UTC.
//     The startSchedule of a ChargingScheduleType with useLocalTime is a local
//     time without an offset: "10:00:00+02:00" and "10:00:00Z" are both a
//     Timestamp of 10:00:00 UTC.
//
// [Unmarshal] is strict with a request of a caller, such as
// [github.com/evcorehq/ocppapi/command.ResetRequest]. It refuses a field and a
// value that the message does not have, and a request without a number, a text
// or a boolean that the spec requires. It refuses an empty list, a name that is
// twice in one object, two fields where the message can hold only one of them,
// and half of a surrogate pair. The error names the field.
//
// Every other message holds what a station sent, and the message library of its
// OCPP version accepted it. So Unmarshal reads what [Marshal] wrote, with these
// differences:
//
//   - A dateTime that the APIs cannot hold gives the nearest one that they can.
//     RFC 3339 allows the year 0000, and google.protobuf.Timestamp starts at
//     0001-01-01T00:00:00Z.
//   - Of a name that is twice in one object, the last value counts. Half of a
//     surrogate pair is U+FFFD.
//   - A list can be empty, and a required decimal can be absent. The events of
//     a station that was deleted have no meter values.
//
// The messages of the Administration API are not of the spec. They keep the
// JSON of Protocol Buffers, as package protojson writes it.
//
// The REST and MCP servers of the engine use this package for every body.
package specjson
