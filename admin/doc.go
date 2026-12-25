// Package admin is the Administration API of the evcore OCPP engine. It
// manages the charging stations that may connect, the security profile of
// each, and the password with which a station authenticates. It does not
// depend on an OCPP version.
//
//	CreateStation          add a station, so that it may connect
//	GetStation             read one station
//	ListStations           read the stations, in pages
//	SetSecurityProfile     change the security profile by hand
//	SetAuthorizationKey    change the password by hand
//	DeleteStation          remove a station, keep an anonymous history
//
// # Passwords
//
// The password of a station is the AuthorizationKey of the OCPP 1.6 Security
// Whitepaper: 16 to 20 bytes, written in hexadecimal (A00.FR.205). The engine
// keeps a salted hash, so it can return a password only in the response that
// makes it. Do not log these messages.
//
// # Errors
//
// The engine answers with these gRPC status codes:
//
//   - InvalidArgument: a field breaks a rule that its comment gives.
//   - NotFound: no station has the station id.
//   - AlreadyExists: CreateStation got the id of a station that exists.
//
// # REST
//
// [RegisterAdministrationServiceHandler] adds the REST paths to a
// grpc-gateway mux. They start with /v1/stations. Package openapi holds the
// document that describes them.
//
// The engine serves this API; this package holds the generated code only.
// The Go code is generated from proto/ocppapi/admin/v1/admin.proto. Do not
// edit the .pb.go files: change the proto and run "make proto".
package admin
