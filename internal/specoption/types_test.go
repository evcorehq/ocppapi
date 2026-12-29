//go:build !functional && !integration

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

// Each datatype of a types package is in a message of an API. The packages have
// no other datatype of the spec.
func TestTypes_used(t *testing.T) {
	t.Parallel()

	var types []protoreflect.FileDescriptor

	seen := used{}

	protoregistry.GlobalFiles.RangeFiles(
		func(file protoreflect.FileDescriptor) bool {
			switch {
			case !strings.HasPrefix(file.Path(), "ocppapi/"):
			case strings.Contains(file.Path(), "/types/"):
				types = append(types, file)

				for index := range file.Extensions().Len() {
					seen.field(file.Extensions().Get(index))
				}
			default:
				for index := range file.Messages().Len() {
					seen.message(file.Messages().Get(index))
				}
			}

			return true
		},
	)

	for _, file := range types {
		for index := range file.Messages().Len() {
			if name := file.Messages().Get(index).FullName(); !seen[name] {
				t.Errorf("no API uses %s", name)
			}
		}

		for index := range file.Enums().Len() {
			if name := file.Enums().Get(index).FullName(); !seen[name] {
				t.Errorf("no API uses %s", name)
			}
		}
	}
}
