//go:build !unit && !integration

package ocpp21_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocppapi/ocpp21/command"
	"github.com/evcorehq/ocppapi/ocpp21/data"
	"github.com/evcorehq/ocppapi/ocpp21/decider"
	"github.com/evcorehq/ocppapi/ocpp21/events"
	"github.com/evcorehq/ocppapi/ocpp21/messages"
	"github.com/evcorehq/ocppapi/ocpp21/types"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

const (
	// The only service of each proto file.
	firstService = 0
	// The first value of an enumeration after UNSPECIFIED.
	firstSpecValue = 1
	// The field that names the Charging Station in every request.
	stationIDField protoreflect.FieldNumber = 1
	// The prefix of a reference in a JSON schema.
	definitions = "#/definitions/"
	// The end of the name of a request.
	requestSuffix = "Request"
)

// schema is the part of a JSON schema of the spec (Part 3) that the tests
// read.
type schema struct {
	Ref         string            `json:"$ref"`
	Type        string            `json:"type"`
	Format      string            `json:"format"`
	Enum        []string          `json:"enum"`
	Required    []string          `json:"required"`
	Properties  map[string]schema `json:"properties"`
	Items       *schema           `json:"items"`
	Definitions map[string]schema `json:"definitions"`
}

// checker compares proto messages with the schema of one OCPP message.
type checker struct {
	definitions map[string]schema
	// checked holds the datatypes compared so far, because some of them
	// appear more than once.
	checked map[protoreflect.FullName]bool
}

// message compares a proto message with its schema: the same fields, with the
// JSON names of the spec. skip is the number of fields that the API adds.
func (c checker) message(
	t *testing.T,
	got protoreflect.MessageDescriptor,
	want schema,
	skip ...string,
) {
	t.Helper()

	if c.checked[got.FullName()] {
		return
	}

	c.checked[got.FullName()] = true

	fields := got.Fields()

	for index := range fields.Len() {
		field := fields.Get(index)
		name := field.JSONName()

		if slices.Contains(skip, name) {
			continue
		}

		property, found := want.Properties[name]
		if !found {
			t.Errorf("%s is not a field of the spec", field.FullName())

			continue
		}

		checkPresence(t, field, want)
		c.field(t, field, property)
	}

	if fields.Len() != len(want.Properties)+len(skip) {
		t.Errorf("%s has %d fields, want %d", got.FullName(), fields.Len(),
			len(want.Properties)+len(skip))
	}
}

// field compares one field with its property.
func (c checker) field(
	t *testing.T,
	got protoreflect.FieldDescriptor,
	want schema,
) {
	t.Helper()

	if want.Items != nil {
		want = *want.Items
	}

	name, isReference := strings.CutPrefix(want.Ref, definitions)
	if !isReference || name == "CustomDataType" {
		checkScalar(t, got, want, name)

		return
	}

	definition := c.definitions[name]

	if definition.Enum != nil {
		c.enum(t, got, name, definition.Enum)

		return
	}

	if got.Message() == nil || string(got.Message().Name()) != name {
		t.Errorf("%s is not a %s", got.FullName(), name)

		return
	}

	c.message(t, got.Message(), definition)
}

// checkPresence checks that a list of the class is a list in the API, and
// that an optional field of the class is optional.
func checkPresence(
	t *testing.T, got protoreflect.FieldDescriptor, class schema,
) {
	t.Helper()

	name := got.JSONName()

	if got.IsList() != (class.Properties[name].Type == "array") {
		t.Errorf("%s: list = %t", got.FullName(), got.IsList())
	}

	if losesOptional(got) && !slices.Contains(class.Required, name) {
		t.Errorf("%s is optional in the spec", got.FullName())
	}
}

// losesOptional reports whether the API cannot tell that the field was not
// sent. An enumeration has UNSPECIFIED for that, and a list is empty.
func losesOptional(field protoreflect.FieldDescriptor) bool {
	return !field.IsList() && field.Kind() != protoreflect.EnumKind &&
		!field.HasPresence()
}

// enum checks that an enumeration holds UNSPECIFIED and then the spec values.
func (checker) enum(
	t *testing.T, field protoreflect.FieldDescriptor, name string,
	want []string,
) {
	t.Helper()

	enum := field.Enum()
	if enum == nil || string(enum.Name()) != name {
		t.Errorf("%s is not a %s", field.FullName(), name)

		return
	}

	// UNSPECIFIED has no spec value. Some schemas list the same values in
	// another order.
	got := specValues(enum)

	want = append([]string{""}, slices.Sorted(slices.Values(want))...)

	slices.Sort(got[firstSpecValue:])

	if !slices.Equal(got, want) {
		t.Errorf("%s = %q, want %q", enum.FullName(), got, want)
	}
}

// specValues returns the option spec_value of each value of the enumeration.
func specValues(enum protoreflect.EnumDescriptor) []string {
	values := make([]string, enum.Values().Len())

	for index := range values {
		values[index] = fmt.Sprint(proto.GetExtension(
			enum.Values().Get(index).Options(), types.E_SpecValue,
		))
	}

	return values
}

// checkScalar checks the kind and the encoding of a field that holds no class
// and no enumeration. name is CustomDataType or empty.
func checkScalar(
	t *testing.T, got protoreflect.FieldDescriptor, want schema, name string,
) {
	t.Helper()

	kind := protoreflect.StringKind
	encoding := types.Encoding_ENCODING_UNSPECIFIED

	switch {
	case name != "" || want.Type == "":
		encoding = types.Encoding_ENCODING_JSON
	case want.Type == "number":
		encoding = types.Encoding_ENCODING_DECIMAL
	case want.Type == "integer":
		kind = protoreflect.Int32Kind
	case want.Type == "boolean":
		kind = protoreflect.BoolKind
	case want.Format == "date-time":
		kind = protoreflect.MessageKind
	default:
	}

	if got.Kind() != kind {
		t.Errorf("%s is a %s, want a %s", got.FullName(), got.Kind(), kind)
	}

	found := proto.GetExtension(got.Options(), types.E_Encoding)
	if found != encoding {
		t.Errorf("%s: encoding = %v, want %v", got.FullName(), found, encoding)
	}
}

// checkMessage compares a message with the schema of the same name.
func checkMessage(
	t *testing.T, message protoreflect.MessageDescriptor, skip ...string,
) {
	t.Helper()

	text, err := os.ReadFile(filepath.Join(
		"testdata", "schemas", string(message.Name())+".json",
	))
	if err != nil {
		t.Fatal(err)
	}

	var want schema

	err = json.Unmarshal(text, &want)
	if err != nil {
		t.Fatal(err)
	}

	checker{
		definitions: want.Definitions,
		checked:     map[protoreflect.FullName]bool{},
	}.message(t, message, want, skip...)
}

// Each message that a Charging Station starts, and its answer, has the fields
// of its JSON schema (Part 3).
func TestMessages_schemas(t *testing.T) {
	t.Parallel()

	list := messages.File_ocppapi_ocpp21_messages_v1_messages_proto.Messages()
	for index := range list.Len() {
		checkMessage(t, list.Get(index))
	}
}

// Each request and response of the Command API has the fields of its JSON
// schema (Part 3). A request has the station id before them.
func TestCommandService_schemas(t *testing.T) {
	t.Parallel()

	methods := command.File_ocppapi_ocpp21_command_v1_command_proto.
		Services().Get(firstService).Methods()

	for index := range methods.Len() {
		method := methods.Get(index)

		if method.Input().Name() != method.Name()+requestSuffix {
			t.Errorf("%s takes a %s", method.Name(), method.Input().Name())
		}

		checkMessage(t, method.Input(), "stationId")
		checkMessage(t, method.Output())
	}
}

// Every request of the Command, Data and Decider APIs names the Charging
// Station in field 1, station_id (Part 4, section 3.1.1).
func TestRequests_stationID(t *testing.T) {
	t.Parallel()

	for _, file := range []protoreflect.FileDescriptor{
		command.File_ocppapi_ocpp21_command_v1_command_proto,
		data.File_ocppapi_ocpp21_data_v1_data_proto,
		decider.File_ocppapi_ocpp21_decider_v1_decider_proto,
	} {
		methods := file.Services().Get(firstService).Methods()
		for index := range methods.Len() {
			input := methods.Get(index).Input()

			field := input.Fields().ByNumber(stationIDField)
			if field == nil || field.Name() != "station_id" ||
				field.Kind() != protoreflect.StringKind {
				t.Errorf("%s: field 1 is not station_id", input.FullName())
			}
		}
	}
}

// The CSMS learns of every message that a Charging Station starts from the
// Events API, except the ones that report nothing: Heartbeat, and the ones that
// only ask the Decider.
func TestEvent_bodies(t *testing.T) {
	t.Parallel()

	bodies := new(events.Event).ProtoReflect().Descriptor().Oneofs().
		ByName("body").Fields()

	got := make([]string, bodies.Len())

	for index := range got {
		got[index] = strings.TrimSuffix(
			string(bodies.Get(index).Message().Name()), requestSuffix,
		)
	}

	want := []string{"Connected", "Disconnected", "CallRefused"}

	list := messages.File_ocppapi_ocpp21_messages_v1_messages_proto.Messages()
	for index := range list.Len() {
		name, isResponse := strings.CutSuffix(
			string(list.Get(index).Name()), "Response",
		)
		name = strings.TrimSuffix(name, requestSuffix)

		if !isResponse && !slices.Contains([]string{
			"Authorize", "Get15118EVCertificate", "GetCertificateStatus",
			"Heartbeat", "PullDynamicScheduleUpdate", "SignCertificate",
			"VatNumberValidation",
		}, name) {
			want = append(want, name)
		}
	}

	slices.Sort(got)
	slices.Sort(want)

	if !slices.Equal(got, want) {
		t.Errorf("Event bodies = %v, want %v", got, want)
	}
}

// The Command API tells the CSMS which CALLERROR the Charging Station sent
// (Part 4, Table 7).
func TestCallError_fields(t *testing.T) {
	t.Parallel()

	fields := new(command.CallError).ProtoReflect().Descriptor().Fields()

	got := make([]string, fields.Len())
	for index := range got {
		got[index] = fields.Get(index).JSONName()
	}

	want := []string{"errorCode", "errorDescription", "errorDetails"}
	if !slices.Equal(got, want) {
		t.Errorf("CallError has %v, want %v", got, want)
	}
}
