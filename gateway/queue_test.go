//go:build !functional && !integration

package gateway_test

import (
	"testing"

	"github.com/evcorehq/ocppapi/gateway"
)

// A station has one key, however its identity is written. An identity of
// another operator, or a node with the same name, has another key.
func TestStationKey(t *testing.T) {
	t.Parallel()

	const want = "station/default/cp-1"

	for name, got := range map[string]string{
		"empty operator":   gateway.StationKey("", "CP-1"),
		"default operator": gateway.StationKey("default", "cp-1"),
	} {
		if got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}

	for name, got := range map[string]string{
		"other operator": gateway.StationKey("sur", "CP-1"),
		"node":           gateway.NodeKey("default/cp-1"),
	} {
		if got == want {
			t.Errorf("%s: has the key of the station", name)
		}
	}
}

// Each run of a node has its own destination, and none is the one of the core.
func TestNodeDestination(t *testing.T) {
	t.Parallel()

	first := gateway.NodeDestination("core", "boot-1")
	second := gateway.NodeDestination("core", "boot-2")

	if first == second || first == gateway.CoreDestination ||
		second == gateway.CoreDestination {
		t.Errorf("got %q and %q", first, second)
	}
}
