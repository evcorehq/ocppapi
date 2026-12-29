//go:build !unit && !integration

package specoption_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	// The protos of the other APIs.
	_ "github.com/evcorehq/ocppapi/admin"
	_ "github.com/evcorehq/ocppapi/command"
	_ "github.com/evcorehq/ocppapi/data"
	_ "github.com/evcorehq/ocppapi/events"
	_ "github.com/evcorehq/ocppapi/gateway"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
)

// carriers are the fields that hold a secret under another name: the new value
// of AuthorizationKey (OCPP 1.6) or BasicAuthPassword (OCPP 2.x), or a whole
// CALL that sets it.
func carriers() []protoreflect.FullName {
	return []protoreflect.FullName{
		"ocppapi.command.v1.ChangeConfigurationRequest.value",
		"ocppapi.command.v1.Exchange.request",
		"ocppapi.gateway.v1.CoreInput.core_message",
		"ocppapi.gateway.v1.Send.data",
		"ocppapi.ocpp21.types.v1.SetVariableDataType.attribute_value",
		"ocppapi.ocpp21.types.v1.VPNType.key",
	}
}

// fields returns every field of the protos of this module.
func fields() []protoreflect.FieldDescriptor {
	var found []protoreflect.FieldDescriptor

	protoregistry.GlobalFiles.RangeFiles(func(
		file protoreflect.FileDescriptor,
	) bool {
		if !strings.HasPrefix(file.Path(), "ocppapi/") {
			return true
		}

		for index := range file.Messages().Len() {
			list := file.Messages().Get(index).Fields()
			for number := range list.Len() {
				found = append(found, list.Get(number))
			}
		}

		return true
	})

	return found
}

// Every field that can hold a password, a token or a PIN carries debug_redact,
// so that a tool that prints a message can hide it, and no other field does.
// The CSMS keeps a password out of every log (A01.FR.09).
func TestSecrets_redacted(t *testing.T) {
	t.Parallel()

	named := regexp.MustCompile(
		`password$|^api_token$|^authorization(_key)?$|_pin$`,
	)

	var want, got []protoreflect.FullName

	for _, field := range fields() {
		if named.MatchString(string(field.Name())) {
			want = append(want, field.FullName())
		}

		options, ok := field.Options().(*descriptorpb.FieldOptions)
		if ok && options.GetDebugRedact() {
			got = append(got, field.FullName())
		}
	}

	want = append(want, carriers()...)

	slices.Sort(want)
	slices.Sort(got)

	if !slices.Equal(got, want) {
		t.Errorf("debug_redact is on %v, want %v", got, want)
	}
}
