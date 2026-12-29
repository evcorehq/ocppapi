package testutil

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocppapi/command"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// The ends of the name of a message in OCPP 2.x.
const (
	requestSuffix  = "Request"
	responseSuffix = "Response"
)

// CheckMessages compares the messages of a proto file with the JSON schemas in
// the folder (OCPP 2.x, Part 3). Each message has the fields of its schema.
// Each schema has a message, or its request is a command of the CSMS.
func CheckMessages(
	t *testing.T, folder string, file protoreflect.FileDescriptor,
) {
	t.Helper()

	const extension = ".json"

	list := file.Messages()
	for index := range list.Len() {
		message := list.Get(index)
		CheckMessage(t, folder+string(message.Name())+extension, message, nil)
	}

	schemas, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}

	commands := Methods(t, command.File_ocppapi_command_v1_command_proto)

	for _, entry := range schemas {
		message := strings.TrimSuffix(entry.Name(), extension)
		action := protoreflect.Name(strings.TrimSuffix(
			strings.TrimSuffix(message, requestSuffix), responseSuffix,
		))

		if commands.ByName(action) == nil &&
			list.ByName(protoreflect.Name(message)) == nil {
			t.Errorf("no message %s", message)
		}
	}
}

// CheckEvents checks that the event has a body for each message of the proto
// file that a Charging Station starts, and for nothing else but the connection
// and a refused CALL. silent are the messages that have no event.
func CheckEvents(
	t *testing.T,
	event protoreflect.MessageDescriptor,
	file protoreflect.FileDescriptor,
	silent []string,
) {
	t.Helper()

	bodies := event.Oneofs().ByName("body").Fields()
	got := make([]string, bodies.Len())

	for index := range got {
		got[index] = strings.TrimSuffix(
			string(bodies.Get(index).Message().Name()), requestSuffix,
		)
	}

	want := []string{"Connected", "Disconnected", "CallRefused"}

	for index := range file.Messages().Len() {
		name := string(file.Messages().Get(index).Name())
		action := strings.TrimSuffix(name, requestSuffix)

		if !strings.HasSuffix(name, responseSuffix) &&
			!slices.Contains(silent, action) {
			want = append(want, action)
		}
	}

	slices.Sort(got)
	slices.Sort(want)

	if !slices.Equal(got, want) {
		t.Errorf("Event bodies = %v, want %v", got, want)
	}
}
