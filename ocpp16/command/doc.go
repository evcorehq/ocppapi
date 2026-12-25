// Package command is the Command API of OCPP 1.6. The CSMS calls the
// [CommandServiceClient] to send an operation that the Central System
// initiates (OCPP 1.6, chapter 5) to a Charge Point, and gets the Charge
// Point's answer back as typed data.
//
// There is one RPC per operation, named as the spec names it (decision D4,
// ADR 0015 in evcorehq/ocpp):
//
//	CancelReservation        OCPP 1.6, section 5.1
//	ChangeAvailability       OCPP 1.6, section 5.2
//	ChangeConfiguration      OCPP 1.6, section 5.3
//	ClearCache               OCPP 1.6, section 5.4
//	ClearChargingProfile     OCPP 1.6, section 5.5
//	DataTransfer             OCPP 1.6, section 5.6
//	GetCompositeSchedule     OCPP 1.6, section 5.7
//	GetConfiguration         OCPP 1.6, section 5.8
//	GetDiagnostics           OCPP 1.6, section 5.9
//	GetLocalListVersion      OCPP 1.6, section 5.10
//	RemoteStartTransaction   OCPP 1.6, section 5.11
//	RemoteStopTransaction    OCPP 1.6, section 5.12
//	ReserveNow               OCPP 1.6, section 5.13
//	Reset                    OCPP 1.6, section 5.14
//	SendLocalList            OCPP 1.6, section 5.15
//	SetChargingProfile       OCPP 1.6, section 5.16
//	TriggerMessage           OCPP 1.6, section 5.17
//	UnlockConnector          OCPP 1.6, section 5.18
//	UpdateFirmware           OCPP 1.6, section 5.19
//
// The operations of the OCPP 1.6 Security Whitepaper:
//
//	CertificateSigned            use cases A02 and A03
//	DeleteCertificate            use case M04
//	ExtendedTriggerMessage       section 5.5
//	GetInstalledCertificateIds   use case M03
//	GetLog                       use case N01
//	InstallCertificate           use case M05
//	SignedUpdateFirmware         use case L01
//
// Each request carries the station id and the fields of the .req message.
// Each response carries the fields of the .conf message.
//
// # Errors
//
// The engine answers with these gRPC status codes:
//
//   - InvalidArgument: the request breaks a rule of the spec. Nothing was
//     sent.
//   - Unavailable: the Charge Point is not connected. Nothing was sent, and
//     the engine keeps no queue of commands. Proposal.
//   - DeadlineExceeded: the Charge Point sent no answer in time.
//   - Aborted: the Charge Point answered with a CALLERROR (OCPP-J 1.6,
//     section 4.2.3). The status carries a [CallError] detail. Proposal.
//
// # REST
//
// [RegisterCommandServiceHandler] adds the REST paths to a grpc-gateway mux:
// POST /v1/stations/{station_id}/ocpp16/ and the name of the operation, with
// the other fields in the body.
//
// The engine serves this API; this package holds the generated code only.
// The Go code is generated from proto/ocppapi/ocpp16/command/v1/command.proto.
// Do not edit the .pb.go files: change the proto and run "make proto".
package command
