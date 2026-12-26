// Package admin is the Administration API of the evcore OCPP engine. It
// manages the charging stations that may connect, the security profile of
// each, and what a station authenticates with: a password, or the subject of
// its certificate. It does not depend on an OCPP version.
//
//	CreateStation          add a station, so that it may connect
//	GetStation             read one station
//	ListStations           read the stations, in pages
//	SetSecurityProfile     change the security profile by hand
//	SetAuthorizationKey    change the password by hand
//	SetCertificateSubject  change what the station certificate must hold
//	DeleteStation          remove a station, keep an anonymous history
//
// [OperatorServiceServer] manages the operators, the companies that run the
// stations. A station id is unique for one operator:
//
//	CreateOperator         add an operator, and make its API token
//	GetOperator            read one operator
//	ListOperators          read the operators, in pages
//	RenameOperator         change the name; the slug stays
//	SetOperatorDecider     change the address of the Decider
//	ReplaceOperatorToken   make a new API token
//	DeleteOperator         remove an operator without stations
//
// # Passwords
//
// The password of a station is the AuthorizationKey of the OCPP 1.6 Security
// Whitepaper: 16 to 20 bytes, written in hexadecimal (A00.FR.205). The engine
// keeps a salted hash, so it can return a password only in the response that
// makes it. Do not log these messages.
//
// # Certificates
//
// In security profile 3 a station authenticates with its certificate. The
// engine compares two values of the subject field with the
// [CertificateSubject] of the station: the commonName is the serial number
// of the station (A00.FR.405), and an organizationName is the CPO, or an
// organization that the CPO trusts (A00.FR.404).
//
// # Errors
//
// The engine answers with these gRPC status codes:
//
//   - InvalidArgument: a field breaks a rule that its comment gives.
//   - NotFound: no station has the station id.
//   - AlreadyExists: CreateStation got the id of a station that exists.
//   - FailedPrecondition: SetSecurityProfile got profile 3 for a station
//     without a certificate subject.
//
// # REST
//
// [RegisterAdministrationServiceHandler] and [RegisterOperatorServiceHandler]
// add the REST paths to a grpc-gateway mux. They start with /v1/stations and
// /v1/operators. Package openapi holds the
// document that describes them.
//
// The engine serves this API; this package holds the generated code only.
// The Go code is generated from admin.proto and operator.proto in
// proto/ocppapi/admin/v1. Do not edit the .pb.go files: change the proto and
// run "make proto".
package admin
