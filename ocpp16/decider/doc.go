// Package decider is the Decider API of OCPP 1.6. The CSMS implements the
// [DeciderServiceServer], and the engine calls it for the business answers
// of the Central System (decision D7, ADR 0016 in evcorehq/ocpp):
//
//	BootNotification   is the Charge Point accepted (OCPP 1.6, section 4.2)
//	Authorize          may this idTag charge (OCPP 1.6, section 4.1)
//	StartTransaction   idTagInfo of the starting idTag (OCPP 1.6, section 4.8)
//	StopTransaction    idTagInfo of the stopping idTag (OCPP 1.6, section 4.10)
//	DataTransfer       the answer to vendor data (OCPP 1.6, section 4.3)
//	SignCertificate    can the CSMS get this certificate signed (OCPP 1.6 Security Whitepaper, use cases A02 and A03)
//
// Each request carries the station id and the fields of the .req message,
// already checked against the spec. Each response carries only the business
// part of the .conf message. The engine fills the rest: currentTime of
// BootNotification.conf and the transactionId of StartTransaction.conf.
//
// # Deadline and fallback
//
// The engine calls with a deadline below the Charge Point's own timeout.
// When the Decider does not answer in time, answers with an error or an
// answer that breaks the spec, or is not set, the engine sends the answer the
// spec defines for that message (ADR 0017 in evcorehq/ocpp):
//
//	BootNotification                    status Pending, with a retry interval
//	StartTransaction, StopTransaction   CALLERROR InternalError; the Charge Point retries (OCPP 1.6, section 3.7.1)
//	Authorize, DataTransfer             CALLERROR InternalError
//	SignCertificate                     status Rejected (OCPP 1.6 Security Whitepaper, A02.FR.12)
//
// The engine never invents a business answer.
//
// The CSMS serves this API; this package holds the generated code only. The
// Go code is generated from proto/ocppapi/ocpp16/decider/v1/decider.proto.
// Do not edit the .pb.go files: change the proto and run "make proto".
package decider
