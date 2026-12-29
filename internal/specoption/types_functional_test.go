//go:build !unit && !integration

package specoption_test

import (
	"strings"
	"testing"

	_ "github.com/evcorehq/ocppapi/admin"
	_ "github.com/evcorehq/ocppapi/command"
	_ "github.com/evcorehq/ocppapi/data"
	_ "github.com/evcorehq/ocppapi/events"
	_ "github.com/evcorehq/ocppapi/gateway"
	_ "github.com/evcorehq/ocppapi/ocpp16/data"
	_ "github.com/evcorehq/ocppapi/ocpp16/decider"
	_ "github.com/evcorehq/ocppapi/ocpp16/events"
	_ "github.com/evcorehq/ocppapi/ocpp201/data"
	_ "github.com/evcorehq/ocppapi/ocpp201/decider"
	_ "github.com/evcorehq/ocppapi/ocpp201/events"
	_ "github.com/evcorehq/ocppapi/ocpp201/messages"
	_ "github.com/evcorehq/ocppapi/ocpp21/data"
	_ "github.com/evcorehq/ocppapi/ocpp21/decider"
	_ "github.com/evcorehq/ocppapi/ocpp21/events"
	_ "github.com/evcorehq/ocppapi/ocpp21/messages"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

// used holds the messages and the enumerations that an API uses.
type used map[protoreflect.FullName]bool

// message adds a message and all that its fields use.
func (u used) message(message protoreflect.MessageDescriptor) {
	if u[message.FullName()] {
		return
	}

	u[message.FullName()] = true

	for index := range message.Fields().Len() {
		u.field(message.Fields().Get(index))
	}
}

// field adds the type of a field.
func (u used) field(field protoreflect.FieldDescriptor) {
	if field.Message() != nil {
		u.message(field.Message())
	}

	if field.Enum() != nil {
		u[field.Enum().FullName()] = true
	}
}

// api adds what a proto of this module uses, and reports whether it is a proto
// of datatypes. The messages of the other ones are the API.
func (u used) api(file protoreflect.FileDescriptor) bool {
	if strings.Contains(file.Path(), "/types/") {
		for index := range file.Extensions().Len() {
			u.field(file.Extensions().Get(index))
		}

		return true
	}

	for index := range file.Messages().Len() {
		u.message(file.Messages().Get(index))
	}

	return false
}

// datatypes returns the names of the messages and the enumerations of a proto.
func datatypes(file protoreflect.FileDescriptor) []protoreflect.FullName {
	const none = 0

	names := make([]protoreflect.FullName, none,
		file.Messages().Len()+file.Enums().Len())

	for index := range file.Messages().Len() {
		names = append(names, file.Messages().Get(index).FullName())
	}

	for index := range file.Enums().Len() {
		names = append(names, file.Enums().Get(index).FullName())
	}

	return names
}

// Each datatype of a types package is in a message of an API. The packages have
// no other datatype of the spec.
func TestTypes_used(t *testing.T) {
	t.Parallel()

	var names []protoreflect.FullName

	seen := used{}

	protoregistry.GlobalFiles.RangeFiles(
		func(file protoreflect.FileDescriptor) bool {
			if strings.HasPrefix(file.Path(), "ocppapi/") && seen.api(file) {
				names = append(names, datatypes(file)...)
			}

			return true
		},
	)

	if names == nil {
		t.Fatal("no datatype found")
	}

	for _, name := range names {
		if !seen[name] {
			t.Errorf("no API uses %s", name)
		}
	}
}
