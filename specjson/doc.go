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
//   - A dateTime is an RFC 3339 text.
//
// [Unmarshal] is strict. It refuses a field and a value that the message does
// not have, and a request without a number, a text or a boolean that the spec
// requires. It refuses an empty list, a name that is twice in one object, two
// fields where the message can hold only one of them, and half of a surrogate
// pair. The error names the field.
//
// The messages of the Administration API are not of the spec. They keep the
// JSON of Protocol Buffers, as package protojson writes it.
//
// The REST and MCP servers of the engine use this package for every body.
package specjson
