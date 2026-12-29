//go:build !functional && !integration

package data_test

import (
	"testing"

	"github.com/evcorehq/ocppapi/data"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// Every request names the charging station in field 1, station_id.
func TestRequests_stationID(t *testing.T) {
	t.Parallel()

	const stationID protoreflect.FieldNumber = 1

	methods := data.File_ocppapi_data_v1_data_proto.Services().
		ByName("DataService").Methods()
	for index := range methods.Len() {
		input := methods.Get(index).Input()

		field := input.Fields().ByNumber(stationID)
		if field == nil || field.Name() != "station_id" ||
			field.Kind() != protoreflect.StringKind {
			t.Errorf("%s: field 1 is not station_id", input.FullName())
		}
	}
}
