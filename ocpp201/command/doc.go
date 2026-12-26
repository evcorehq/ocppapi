// Package command is the Command API of OCPP 2.0.1. The CSMS calls the
// [CommandServiceClient] to send a message that the CSMS starts (Edition 4,
// Part 2, Messages) to a Charging Station, and gets the Charging Station's
// answer back as typed data.
//
// There is one RPC per message, named as the spec names it (ADR 0015 in
// evcorehq/ocpp):
//
//	CancelReservation           Messages, section 1.3
//	CertificateSigned           Messages, section 1.4
//	ChangeAvailability          Messages, section 1.5
//	ClearCache                  Messages, section 1.6
//	ClearChargingProfile        Messages, section 1.7
//	ClearDisplayMessage         Messages, section 1.8
//	ClearVariableMonitoring     Messages, section 1.10
//	CostUpdated                 Messages, section 1.11
//	CustomerInformation         Messages, section 1.12
//	DataTransfer                Messages, section 1.13
//	DeleteCertificate           Messages, section 1.14
//	GetBaseReport               Messages, section 1.17
//	GetChargingProfiles         Messages, section 1.19
//	GetCompositeSchedule        Messages, section 1.20
//	GetDisplayMessages          Messages, section 1.21
//	GetInstalledCertificateIds  Messages, section 1.22
//	GetLocalListVersion         Messages, section 1.23
//	GetLog                      Messages, section 1.24
//	GetMonitoringReport         Messages, section 1.25
//	GetReport                   Messages, section 1.26
//	GetTransactionStatus        Messages, section 1.27
//	GetVariables                Messages, section 1.28
//	InstallCertificate          Messages, section 1.30
//	RequestStartTransaction     Messages, section 1.44
//	RequestStopTransaction      Messages, section 1.45
//	ReserveNow                  Messages, section 1.47
//	Reset                       Messages, section 1.48
//	SendLocalList               Messages, section 1.50
//	SetChargingProfile          Messages, section 1.51
//	SetDisplayMessage           Messages, section 1.52
//	SetMonitoringBase           Messages, section 1.53
//	SetMonitoringLevel          Messages, section 1.54
//	SetNetworkProfile           Messages, section 1.55
//	SetVariableMonitoring       Messages, section 1.56
//	SetVariables                Messages, section 1.57
//	TriggerMessage              Messages, section 1.61
//	UnlockConnector             Messages, section 1.62
//	UpdateFirmware              Messages, section 1.64
//
// Each request carries the station id and the fields of the request in the
// spec. Each response carries the fields of the Charging Station's response.
// What the Charging Station sends afterwards, for example the
// NotifyReportRequests after GetBaseReport, comes through the Events API.
//
// # Errors
//
// The engine answers with a gRPC status:
//
//	INVALID_ARGUMENT    the request breaks a rule of the spec; not sent
//	UNAVAILABLE         the Charging Station is not connected; not sent
//	DEADLINE_EXCEEDED   the Charging Station sent no answer in time
//	ABORTED             the Charging Station answered with a CALLERROR; the
//	                    status has a [CallError] detail
//
// The engine serves this API; this package holds the generated code only. The
// Go code is generated from proto/ocppapi/ocpp201/command/v1/command.proto. Do
// not edit the .pb.go files: change the proto and run "make proto".
package command
