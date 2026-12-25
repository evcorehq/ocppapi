// Package command is the Command API of OCPP 2.1. The CSMS calls the
// [CommandServiceClient] to send a message that the CSMS starts (Edition 2,
// Part 2, Messages) to a Charging Station, and gets the Charging Station's
// answer back as typed data.
//
// There is one RPC per message, named as the spec names it (ADR 0015 in
// evcorehq/ocpp):
//
//	AFRRSignal                   Messages, section 1.2
//	AdjustPeriodicEventStream    Messages, section 1.1
//	CancelReservation            Messages, section 1.6
//	CertificateSigned            Messages, section 1.7
//	ChangeAvailability           Messages, section 1.8
//	ChangeTransactionTariff      Messages, section 1.9
//	ClearCache                   Messages, section 1.10
//	ClearChargingProfile         Messages, section 1.11
//	ClearDERControl              Messages, section 1.12
//	ClearDisplayMessage          Messages, section 1.13
//	ClearTariffs                 Messages, section 1.15
//	ClearVariableMonitoring      Messages, section 1.16
//	CostUpdated                  Messages, section 1.18
//	CustomerInformation          Messages, section 1.19
//	DataTransfer                 Messages, section 1.20
//	DeleteCertificate            Messages, section 1.21
//	GetBaseReport                Messages, section 1.24
//	GetChargingProfiles          Messages, section 1.27
//	GetCompositeSchedule         Messages, section 1.28
//	GetDERControl                Messages, section 1.29
//	GetDisplayMessages           Messages, section 1.30
//	GetInstalledCertificateIds   Messages, section 1.31
//	GetLocalListVersion          Messages, section 1.32
//	GetLog                       Messages, section 1.33
//	GetMonitoringReport          Messages, section 1.34
//	GetPeriodicEventStream       Messages, section 1.35
//	GetReport                    Messages, section 1.36
//	GetTariffs                   Messages, section 1.37
//	GetTransactionStatus         Messages, section 1.38
//	GetVariables                 Messages, section 1.39
//	InstallCertificate           Messages, section 1.41
//	NotifyAllowedEnergyTransfer  Messages, section 1.44
//	RequestBatterySwap           Messages, section 1.65
//	RequestStartTransaction      Messages, section 1.66
//	RequestStopTransaction       Messages, section 1.67
//	ReserveNow                   Messages, section 1.69
//	Reset                        Messages, section 1.70
//	SendLocalList                Messages, section 1.72
//	SetChargingProfile           Messages, section 1.73
//	SetDERControl                Messages, section 1.75
//	SetDefaultTariff             Messages, section 1.74
//	SetDisplayMessage            Messages, section 1.76
//	SetMonitoringBase            Messages, section 1.77
//	SetMonitoringLevel           Messages, section 1.78
//	SetNetworkProfile            Messages, section 1.79
//	SetVariableMonitoring        Messages, section 1.80
//	SetVariables                 Messages, section 1.81
//	TriggerMessage               Messages, section 1.85
//	UnlockConnector              Messages, section 1.86
//	UpdateDynamicSchedule        Messages, section 1.88
//	UpdateFirmware               Messages, section 1.89
//	UsePriorityCharging          Messages, section 1.90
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
// Go code is generated from proto/ocppapi/ocpp21/command/v1/command.proto. Do
// not edit the .pb.go files: change the proto and run "make proto".
package command
