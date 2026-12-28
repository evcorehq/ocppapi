// Package gateway is the gateway contract: the messages that join an OCPP-J
// gateway, which holds the charging station sockets, to the core, which runs
// the OCPP sessions.
//
// The gateway moves raw text only. It never parses OCPP. The core decides
// everything that OCPP decides: whether a station may connect, which
// subprotocol it uses, and what goes on the wire.
//
// # Messages
//
// The contract has seven messages:
//
//	Gateway to core           Core to gateway
//	Connect                   ConnectResult (Accepted or Refused)
//	Frame                     FrameHandled, Send
//	Closed                    Close
//
// A [GatewayMessage] carries one message from the gateway to the core. A
// [CoreMessage] carries one message from the core to the gateway. Both carry
// the slug of the operator, the station id, the connection id and the gateway
// node id. The slug is needed because a station id is unique only for one
// operator. An empty slug means the operator "default". A GatewayMessage also
// carries the agreed subprotocol, so a core that has no record for a station
// rebuilds the link from any message. A message for a connection other than the
// station's current one is dropped.
//
// The gateway numbers the frames of each connection, and the core confirms the
// ones that it is done with ([FrameHandled]). So the gateway knows how many
// frames of a station still wait.
//
// Both can carry a traceparent, the W3C trace context of the message, so one
// trace follows it through both programs. It is optional and never changes how
// a message is handled.
//
// Each gateway node also sends a [NodeHeartbeat] every 10 seconds. A node
// silent for 30 seconds is gone, and a new boot id means that it restarted.
//
// # Transport
//
// The messages travel through a queue, github.com/evcorehq/ocppqueue, whose
// server the operator of the engine chooses.
//
//   - A message to the core goes to [CoreDestination], which all core instances
//     read together. Its body is a [CoreInput].
//   - A message to a gateway node goes to the [NodeDestination] of the run of the
//     node that holds the socket. Its body is a [CoreMessage].
//
// The key of a message is the [StationKey], or the [NodeKey] for a heartbeat.
// Encode a body with [google.golang.org/protobuf/proto.Marshal] and decode it
// with [google.golang.org/protobuf/proto.Unmarshal].
//
// Every message of one station travels in order, and one core instance
// serves a station at a time. Delivery is at least once, so a receiver can
// see the same message twice and must apply it only once.
//
// # Connection ids
//
// The gateway gives each socket a new connection id when the station
// connects, and never reuses it. Connection ids and boot ids are UUIDs of
// version 7 (RFC 9562 section 5.7), so the core can order two ids of one
// node without state. When a station connects again, the newest
// connection wins and the core closes the old one. A message whose connection
// id names a closed socket is dropped.
//
// The Go types of the messages are generated from
// proto/ocppapi/gateway/v1/gateway.proto. Do not edit the .pb.go file: change
// the proto and run "make proto".
package gateway
