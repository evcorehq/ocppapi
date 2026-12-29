//go:build !functional && !integration

package data_test

import (
	"testing"

	"github.com/evcorehq/ocppapi/data"
	"github.com/evcorehq/ocppapi/internal/testutil"
)

// Every request names the charging station in field 1, station_id.
func TestRequests_stationID(t *testing.T) {
	t.Parallel()

	testutil.CheckStationID(t, data.File_ocppapi_data_v1_data_proto)
}
