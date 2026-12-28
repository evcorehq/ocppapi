package gateway

import (
	"cmp"
	"strings"
)

// CoreDestination is the queue destination that all core instances read
// together. The body of its messages is a [CoreInput].
const CoreDestination = "core"

// DefaultOperator is the slug that an empty operator slug means.
const DefaultOperator = "default"

// The first part of a name on the queue says what the name is for, so a station
// and a gateway node never share a name.
const (
	stationPrefix = "station/"
	nodePrefix    = "gateway/"
)

// separator stands between the parts of a name. A slug and a boot id never hold
// it.
const separator = "/"

// NodeDestination returns the queue destination that one run of a gateway node
// reads. bootID is the [NodeHeartbeat] boot id of that run. The body of its
// messages is a [CoreMessage].
func NodeDestination(gatewayID, bootID string) string {
	return NodeKey(gatewayID) + separator + bootID
}

// NodeKey returns the queue key of the heartbeats of a gateway node.
func NodeKey(gatewayID string) string {
	return nodePrefix + gatewayID
}

// StationKey returns the queue key of every message of a station: the slug of
// its operator and its identity. An empty slug means [DefaultOperator].
//
// Station identities are compared without regard to case, so the key is in
// lower case. Both sides must use this function, or the messages of a station
// get two orders.
func StationKey(operatorSlug, stationID string) string {
	slug := cmp.Or(operatorSlug, DefaultOperator)

	return stationPrefix + strings.ToLower(slug+separator+stationID)
}
