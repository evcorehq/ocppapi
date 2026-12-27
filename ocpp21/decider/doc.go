// Package decider is the Decider API of OCPP 2.1. The CSMS implements the
// [DeciderServiceServer], and the engine calls it for the business answers of
// the CSMS (ADR 0016 in evcorehq/ocpp):
//
//	Authorize          may this idToken charge (functional block C)
//	BootNotification   is the Charging Station accepted (use cases B01 to B03)
//	DataTransfer       the answer to vendor data (use case P02)
//	SignCertificate    can the CSMS get this certificate signed (A02 and A03)
//	TransactionEvent   the status of the idToken, and the cost (block E)
//
//	Get15118EVCertificate      a contract certificate for an EV (M01 and M02)
//	GetCertificateStatus       the OCSP status of a certificate (M06)
//	NotifyEVChargingNeeds      will the CSMS send a charging profile (K15, K17 to K19)
//	NotifyEVChargingSchedule   is the schedule of the EV within the limits (K15)
//	NotifySettlement           the receipt of a payment (C21)
//	OpenPeriodicEventStream    does the CSMS accept the stream (N11)
//	PullDynamicScheduleUpdate  the limits of a dynamic charging profile (K28)
//	VatNumberValidation        is the VAT number valid (C18)
//
// Each request carries the station id and the request that the Charging
// Station sent, already checked against the spec. Each response carries the
// answer. The engine fills currentTime of the BootNotificationResponse.
//
// # Deadline and fallback
//
// The engine calls with a deadline below the Charging Station's own timeout.
// When the Decider does not answer in time, answers with an error or an
// answer that breaks the spec, or is not set, the engine sends the answer the
// spec defines for that message (ADR 0017 in evcorehq/ocpp):
//
//	BootNotification                     status Pending, with a retry interval
//	SignCertificate                      status Rejected (A02.FR.12)
//	TransactionEvent without an idToken  an empty TransactionEventResponse
//	TransactionEvent with an idToken     CALLERROR InternalError; the Charging Station sends it again (E13)
//	Get15118EVCertificate                status Failed, with an empty exiResponse
//	GetCertificateStatus                 status Failed (M06.FR.04)
//	NotifyEVChargingNeeds                status Rejected, or NoChargingProfile for ISO 15118-20
//	NotifySettlement                     an empty NotifySettlementResponse
//	OpenPeriodicEventStream              status Rejected (N11.FR.05)
//	PullDynamicScheduleUpdate            status Rejected
//	Every other message                  CALLERROR InternalError
//
// The engine never invents a business answer.
//
// The CSMS serves this API; this package holds the generated code only. The
// Go code is generated from proto/ocppapi/ocpp21/decider/v1/decider.proto.
// Do not edit the .pb.go files: change the proto and run "make proto".
package decider
