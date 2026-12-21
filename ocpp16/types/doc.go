// Package types holds the OCPP 1.6 data types (OCPP 1.6, chapter 7) that the
// Command, Events and Decider APIs share, such as [IdTagInfo],
// [ChargingProfile] and [MeterValue], and their enumerations.
//
// The names follow the spec. A proto field "id_tag" has the JSON name
// "idTag", as in the spec. An enum value is the spec value in upper snake
// case after the enum name: [AuthorizationStatus] "ConcurrentTx" is
// [AuthorizationStatus_AUTHORIZATION_STATUS_CONCURRENT_TX]. The zero value of
// every enum is UNSPECIFIED, which is never a spec value; on an optional
// field it means "not sent".
//
// The spec's own types map as follows:
//
//	Spec          Here
//	integer       int32
//	decimal       string, the decimal text, never a float
//	dateTime      google.protobuf.Timestamp
//	CiString      string
//	optional      proto3 optional field or message field
//
// This package describes shape only. The engine checks every value against
// the spec when it converts it to the types of
// github.com/evcorehq/ocpp16types.
//
// The Go code in this package is generated from
// proto/ocppapi/ocpp16/types/v1/types.proto. Do not edit the .pb.go file:
// change the proto and run "make proto".
package types
