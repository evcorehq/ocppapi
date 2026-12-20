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
// The contract has six messages, three in each direction:
//
//	Gateway to core           Core to gateway
//	Connect                   ConnectResult (Accepted or Refused)
//	Frame                     Send
//	Closed                    Close
//
// A [GatewayMessage] carries one message from the gateway to the core. A
// [CoreMessage] carries one message from the core to the gateway. Both carry
// the station id and the connection id.
//
// # Transport
//
// The contract does not name a transport. The messages travel through a
// queue, keyed by station id: PostgreSQL by default, NATS JetStream or Kafka
// by setting. The queue adapters are not in this package. Encode a message
// with [google.golang.org/protobuf/proto.Marshal] and decode it with
// [google.golang.org/protobuf/proto.Unmarshal].
//
// Every message of one station travels in order, and one core instance
// serves a station at a time. Delivery is at least once, so a receiver can
// see the same message twice and must apply it only once.
//
// # Connection ids
//
// The gateway gives each socket a new connection id when the station
// connects, and never reuses it. When a station connects again, the newest
// connection wins and the core closes the old one. A message whose connection
// id names a closed socket is dropped.
//
// The Go code in this package is generated from
// proto/ocppapi/gateway/v1/gateway.proto. Do not edit the .pb.go file: change
// the proto and run "make proto".
package gateway
