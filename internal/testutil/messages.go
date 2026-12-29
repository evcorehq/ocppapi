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

	got := bodiesOf(t, event)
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

// bodiesOf returns the actions of the bodies of an event. Each body has the
// name of its action.
func bodiesOf(t *testing.T, event protoreflect.MessageDescriptor) []string {
	t.Helper()

	bodies := event.Oneofs().ByName("body").Fields()
	names := make([]string, bodies.Len())

	for index := range names {
		body := bodies.Get(index)
		names[index] = strings.TrimSuffix(
			string(body.Message().Name()), requestSuffix,
		)

		if letters(string(body.Name())) != letters(names[index]) {
			t.Errorf("%s holds a %s", body.FullName(), names[index])
		}
	}

	return names
}

// CheckDecider checks the Decider API of OCPP 2.x. Its RPCs are the actions.
// Each one takes the station id with the request of the spec, and returns the
// answer of the spec. Only BootNotification returns a part of its answer: the
// engine adds the time.
func CheckDecider(
	t *testing.T,
	folder string,
	decider protoreflect.FileDescriptor,
	messages protoreflect.FileDescriptor,
	actions []string,
) {
	t.Helper()

	CheckStationID(t, decider)

	if got := MethodNames(t, decider); !slices.Equal(got, actions) {
		t.Errorf("%s has %v, want %v", decider.Path(), got, actions)
	}

	list := messages.Messages()

	methods := Methods(t, decider)
	for index := range methods.Len() {
		method := methods.Get(index)
		request := method.Name() + requestSuffix
		response := method.Name() + responseSuffix

		checkWrapper(t, method.Input(), "request", list.ByName(request))

		if method.Name() == "BootNotification" {
			CheckMessage(t, folder+string(response)+".json",
				method.Output(), nil, "currentTime", "customData")

			continue
		}

		checkWrapper(t, method.Output(), "response", list.ByName(response))
	}
}

// checkWrapper checks that the last field of the message has the name and holds
// want. The only field before it is the station id.
func checkWrapper(
	t *testing.T, message protoreflect.MessageDescriptor,
	name protoreflect.Name, want protoreflect.MessageDescriptor,
) {
	t.Helper()

	fields := message.Fields()

	const (
		onlyField   = 1
		withStation = 2
	)

	last := fields.Get(fields.Len() - onlyField)
	if want == nil || last.Name() != name || last.Message() != want {
		t.Errorf("%s is not the %s of the spec", last.FullName(), name)
	}

	if fields.Len() > withStation {
		t.Errorf("%s has %d fields", message.FullName(), fields.Len())
	}
}
