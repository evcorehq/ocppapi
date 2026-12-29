package testutil

import (
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// firstService is the only service of each proto file.
const firstService = 0

// Methods returns the RPCs of the only service of a proto file.
//
//nolint:ireturn // protoreflect descriptors are interfaces
func Methods(
	t *testing.T, file protoreflect.FileDescriptor,
) protoreflect.MethodDescriptors {
	t.Helper()

	const one = 1

	if file.Services().Len() != one {
		t.Fatalf("%s: want one service", file.Path())
	}

	return file.Services().Get(firstService).Methods()
}

// MethodNames returns the names of the RPCs of the only service of a proto
// file.
func MethodNames(t *testing.T, file protoreflect.FileDescriptor) []string {
	t.Helper()

	methods := Methods(t, file)
	names := make([]string, methods.Len())

	for index := range names {
		names[index] = string(methods.Get(index).Name())
	}

	return names
}

// CheckStationID checks that every request of the only service of a proto file
// names the station in field 1, station_id.
func CheckStationID(t *testing.T, file protoreflect.FileDescriptor) {
	t.Helper()

	const stationID = 1

	methods := Methods(t, file)
	for index := range methods.Len() {
		input := methods.Get(index).Input()

		field := input.Fields().ByNumber(stationID)
		if field == nil || field.Name() != "station_id" ||
			field.Kind() != protoreflect.StringKind {
			t.Errorf("%s: field 1 is not station_id", input.FullName())
		}
	}
}
