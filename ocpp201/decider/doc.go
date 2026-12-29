// Package decider is the Decider API of OCPP 2.0.1. The CSMS implements the
// [DeciderServiceServer], and the engine calls it for the business answers of
// the CSMS (ADR 0016 in evcorehq/ocpp):
//
//	Authorize                  may this idToken charge (functional block C)
//	BootNotification           is the Charging Station accepted (use cases B01 to B03)
//	DataTransfer               the answer to vendor data (use case P02)
//	Get15118EVCertificate      a contract certificate for an EV (M01 and M02)
//	GetCertificateStatus       the OCSP status of a certificate (M06)
//	NotifyEVChargingNeeds      will the CSMS send a charging profile (K15 and K17)
//	NotifyEVChargingSchedule   is the schedule of the EV within the limits (K15)
//	SignCertificate            can the CSMS get this certificate signed (A02 and A03)
//	TransactionEvent           the status of the idToken, and the cost (block E)
//
// Each request carries the station id and the request that the Charging
// Station sent, already checked against the spec. Each response carries the
// answer. The engine fills currentTime of the BootNotificationResponse.
//
// # Deadline and fallback
//
// The engine calls with a deadline below the Charging Station's own timeout.
// When the Decider gives no answer, or one that breaks the spec, the engine
// sends the answer that the spec defines for the message. The comment of
// [DeciderServiceServer] lists it for each one.
//
// The engine never invents a business answer.
//
// The CSMS serves this API; this package holds the generated code only. The
// Go code is generated from proto/ocppapi/ocpp201/decider/v1/decider.proto.
// Do not edit the .pb.go files: change the proto and run "make proto".
package decider
