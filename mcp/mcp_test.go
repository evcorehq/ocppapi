//go:build !functional && !integration

package mcp_test

import (
	"encoding/json"
	"regexp"
	"slices"
	"testing"

	"github.com/evcorehq/ocppapi/admin"
	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/data"
	"github.com/evcorehq/ocppapi/internal/specoption"
	"github.com/evcorehq/ocppapi/internal/testutil"
	"github.com/evcorehq/ocppapi/mcp"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// notFound is the index of an element that a slice does not have.
const notFound = -1

// oneItem is the least length of a list of the spec.
const oneItem = 1

// noItem is the least length of a list that may be empty.
const noItem = 0

// typeObject is the type of a message.
const typeObject = "object"

// schema is the part of a JSON Schema that the tests read.
type schema struct {
	Type                 string            `json:"type"`
	Description          string            `json:"description"`
	Format               string            `json:"format"`
	Enum                 []string          `json:"enum"`
	Properties           map[string]schema `json:"properties"`
	Required             []string          `json:"required"`
	MinItems             int               `json:"minItems"`
	Items                *schema           `json:"items"`
	AdditionalProperties *bool             `json:"additionalProperties"`
}

// tool returns the tool with the name.
func tool(t *testing.T, name string) mcp.Tool {
	t.Helper()

	tools := mcp.Tools()

	index := slices.IndexFunc(tools, func(candidate mcp.Tool) bool {
		return candidate.Name == name
	})
	if index == notFound {
		t.Fatalf("no tool %s", name)
	}

	return tools[index]
}

// input returns the input schema of the tool with the name.
func input(t *testing.T, name string) schema {
	t.Helper()

	var result schema

	err := json.Unmarshal(tool(t, name).InputSchema, &result)
	if err != nil {
		t.Fatal(err)
	}

	return result
}

// services lists the services that an agent can call.
func services() []protoreflect.ServiceDescriptor {
	return []protoreflect.ServiceDescriptor{
		admin.File_ocppapi_admin_v1_admin_proto.Services().
			ByName("AdministrationService"),
		admin.File_ocppapi_admin_v1_operator_proto.Services().
			ByName("OperatorService"),
		command.File_ocppapi_command_v1_command_proto.Services().
			ByName("CommandService"),
		data.File_ocppapi_data_v1_data_proto.Services().
			ByName("DataService"),
	}
}

// Each RPC of the Administration, Command and Data APIs is one tool, and
// there is no other tool.
func TestTools_methods(t *testing.T) {
	t.Parallel()

	want := map[string]string{}

	for _, service := range services() {
		methods := service.Methods()
		for i := range methods.Len() {
			name := string(methods.Get(i).Name())
			want[name] = "/" + string(service.FullName()) + "/" + name
		}
	}

	tools := mcp.Tools()
	if len(tools) != len(want) {
		t.Errorf("%d tools, want %d", len(tools), len(want))
	}

	for _, got := range tools {
		if got.Method != want[got.Name] {
			t.Errorf("%s: method = %q, want %q",
				got.Name, got.Method, want[got.Name])
		}
	}
}

// Every tool has a name that every MCP client takes, and a description.
func TestTools_nameAndDescription(t *testing.T) {
	t.Parallel()

	name := regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

	for _, got := range mcp.Tools() {
		if !name.MatchString(got.Name) || got.Description == "" {
			t.Errorf("tool %+v", got)
		}
	}
}

// checkProperties checks that the schema has each field of the message, with
// its JSON name and a comment, and allows nothing else.
func checkProperties(
	t *testing.T, got schema, message protoreflect.MessageDescriptor,
) {
	t.Helper()

	fields := message.Fields()
	asText := regexp.MustCompile(`as JSON\s+text|decimal\s+text`)

	if got.Type != typeObject || got.AdditionalProperties == nil ||
		*got.AdditionalProperties || len(got.Properties) != fields.Len() {
		t.Errorf("%s: schema = %+v", message.FullName(), got)
	}

	for i := range fields.Len() {
		field := fields.Get(i)

		property := got.Properties[field.JSONName()]
		if property.Description == "" ||
			asText.MatchString(property.Description) {
			t.Errorf("%s: description = %q",
				field.FullName(), property.Description)
		}

		checkValue(t, property, field)
	}
}

// leastOf returns the least length of a list.
func leastOf(field protoreflect.FieldDescriptor) int {
	if specoption.MayBeEmpty(field) {
		return noItem
	}

	return oneItem
}

// checkValue checks that the schema of a field has the type and the values of
// the JSON of the spec, down to the last message.
func checkValue(
	t *testing.T, got schema, field protoreflect.FieldDescriptor,
) {
	t.Helper()

	if field.IsList() {
		if got.Type != "array" || got.Items == nil ||
			got.MinItems != leastOf(field) {
			t.Fatalf("%s: schema = %+v", field.FullName(), got)
		}

		checkItem(t, *got.Items, field)

		return
	}

	checkItem(t, got, field)
}

// checkItem checks the schema of one value of a field.
func checkItem(
	t *testing.T, got schema, field protoreflect.FieldDescriptor,
) {
	t.Helper()

	want := testutil.JSONType(field)
	if got.Type != want {
		t.Errorf("%s: type = %q, want %q", field.FullName(), got.Type, want)
	}

	if want == typeObject {
		checkProperties(t, got, field.Message())
	}

	if field.Enum() != nil &&
		!slices.Equal(got.Enum, testutil.EnumValues(field.Enum())) {
		t.Errorf("%s: values = %q", field.FullName(), got.Enum)
	}
}

func TestTools_properties(t *testing.T) {
	t.Parallel()

	for _, service := range services() {
		methods := service.Methods()
		for i := range methods.Len() {
			method := methods.Get(i)
			checkProperties(
				t, input(t, string(method.Name())), method.Input(),
			)
		}
	}
}

// A schema says which fields the proto requires, and the shape of each value
// in the JSON of the spec.
func TestTools_schema(t *testing.T) {
	t.Parallel()

	reset := input(t, "Reset")

	if !slices.Equal(reset.Required, []string{"stationId", "type"}) {
		t.Errorf("Reset: required = %v", reset.Required)
	}

	reserve := input(t, "ReserveNow")
	if got := reserve.Properties["expiryDateTime"]; got.Type != "string" ||
		got.Format != "date-time" {
		t.Errorf("ReserveNow: expiryDateTime = %+v", got)
	}

	if got := reserve.Properties["evseId"]; got.Type != "integer" {
		t.Errorf("ReserveNow: evseId = %+v", got)
	}

	send := input(t, "SendLocalList")
	list := send.Properties["localAuthorizationList"]

	if list.Type != "array" || list.Items == nil ||
		!slices.Equal(list.Items.Required, []string{"idToken"}) ||
		list.Items.Properties["idTokenInfo"].Type != typeObject {
		t.Errorf("SendLocalList: localAuthorizationList = %+v", list)
	}
}

// An enumeration has every value of the spec, and not UNSPECIFIED.
func TestTools_enumeration(t *testing.T) {
	t.Parallel()

	got := input(t, "Reset").Properties["type"].Enum
	want := []string{
		"Immediate", "OnIdle", "ImmediateAndResume", "Soft", "Hard",
	}

	if !slices.Equal(got, want) {
		t.Errorf("type of Reset = %v, want %v", got, want)
	}
}

// Only the tools that change nothing are read-only. A command always reaches
// the station, so none is.
func TestTools_readOnly(t *testing.T) {
	t.Parallel()

	var got []string

	for _, candidate := range mcp.Tools() {
		if candidate.ReadOnly {
			got = append(got, candidate.Name)
		}
	}

	slices.Sort(got)

	want := []string{
		"GetOperator", "GetState", "GetStation", "GetTransaction",
		"ListOperators", "ListStations", "ListTransactions", "ListVariables",
	}
	if !slices.Equal(got, want) {
		t.Errorf("read-only tools = %v, want %v", got, want)
	}
}
