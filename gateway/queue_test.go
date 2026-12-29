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
