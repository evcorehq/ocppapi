// Package decider will hold the Decider API of OCPP 2.0.1. The Decider API
// is the gRPC service that the CSMS implements (decision D7). The engine
// asks it for the business answers, such as whether to accept an Authorize.
// With no Decider, or when it does not answer in time, the engine sends the
// spec fallback.
//
// This package is a placeholder. It holds no code yet: the proto and the
// generated Go code come in milestone M4 of the engine plan.
package decider
