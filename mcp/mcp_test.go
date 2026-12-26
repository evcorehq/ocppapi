//go:build !functional && !integration

package mcp_test

import (
	"encoding/json"
	"regexp"
	"slices"
	"testing"

	"github.com/evcorehq/ocppapi/admin"
	"github.com/evcorehq/ocppapi/mcp"
	"github.com/evcorehq/ocppapi/ocpp16/command"
	"github.com/evcorehq/ocppapi/ocpp16/data"
	command201 "github.com/evcorehq/ocppapi/ocpp201/command"
	data201 "github.com/evcorehq/ocppapi/ocpp201/data"
	command21 "github.com/evcorehq/ocppapi/ocpp21/command"
	data21 "github.com/evcorehq/ocppapi/ocpp21/data"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// notFound is the index of an element that a slice does not have.
const notFound = -1

// The names of the services of each OCPP version.
const (
	commandService = "CommandService"
	dataService    = "DataService"
)

// schema is the part of a JSON Schema that the tests read.
type schema struct {
	Type                 string            `json:"type"`
	Description          string            `json:"description"`
	Format               string            `json:"format"`
	Enum                 []string          `json:"enum"`
	Properties           map[string]schema `json:"properties"`
	Required             []string          `json:"required"`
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

// services lists the services that an agent can call, and the prefix of
// their tools.
func services() map[protoreflect.ServiceDescriptor]string {
	return map[protoreflect.ServiceDescriptor]string{
		admin.File_ocppapi_admin_v1_admin_proto.Services().
			ByName("AdministrationService"): "",
		admin.File_ocppapi_admin_v1_operator_proto.Services().
			ByName("OperatorService"): "",
		command.File_ocppapi_ocpp16_command_v1_command_proto.Services().
			ByName(commandService): "ocpp16_",
		data.File_ocppapi_ocpp16_data_v1_data_proto.Services().
			ByName(dataService): "ocpp16_",
		command201.File_ocppapi_ocpp201_command_v1_command_proto.Services().
			ByName(commandService): "ocpp201_",
		data201.File_ocppapi_ocpp201_data_v1_data_proto.Services().
			ByName(dataService): "ocpp201_",
		command21.File_ocppapi_ocpp21_command_v1_command_proto.Services().
			ByName(commandService): "ocpp21_",
		data21.File_ocppapi_ocpp21_data_v1_data_proto.Services().
			ByName(dataService): "ocpp21_",
	}
}

// Each RPC of the Administration, Command and Data APIs is one tool, and
// there is no other tool.
func TestTools_methods(t *testing.T) {
	t.Parallel()

	want := map[string]string{}

	for service, prefix := range services() {
		methods := service.Methods()
		for i := range methods.Len() {
			name := string(methods.Get(i).Name())
			want[prefix+name] = "/" + string(service.FullName()) + "/" + name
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
// its JSON name, and allows nothing else.
func checkProperties(
	t *testing.T, got schema, message protoreflect.MessageDescriptor,
) {
	t.Helper()

	fields := message.Fields()

	if got.Type != "object" || got.AdditionalProperties == nil ||
		*got.AdditionalProperties || len(got.Properties) != fields.Len() {
		t.Errorf("%s: schema = %+v", message.FullName(), got)
	}

	for i := range fields.Len() {
		property := got.Properties[fields.Get(i).JSONName()]
		if property.Type == "" || property.Description == "" {
			t.Errorf("%s: property = %+v", fields.Get(i).FullName(), property)
		}
	}
}

func TestTools_properties(t *testing.T) {
	t.Parallel()

	for service, prefix := range services() {
		methods := service.Methods()
		for i := range methods.Len() {
			method := methods.Get(i)
			checkProperties(
				t, input(t, prefix+string(method.Name())), method.Input(),
			)
		}
	}
}

// A schema says which fields the proto requires, and the shape of each value
// in the JSON mapping of protobuf.
func TestTools_schema(t *testing.T) {
	t.Parallel()

	reset := input(t, "ocpp16_Reset")

	if !slices.Equal(reset.Required, []string{"stationId", "type"}) {
		t.Errorf("Reset: required = %v", reset.Required)
	}

	reserve := input(t, "ocpp16_ReserveNow")
	if got := reserve.Properties["expiryDate"]; got.Type != "string" ||
		got.Format != "date-time" {
		t.Errorf("ReserveNow: expiryDate = %+v", got)
	}

	if got := reserve.Properties["connectorId"]; got.Type != "integer" {
		t.Errorf("ReserveNow: connectorId = %+v", got)
	}

	send := input(t, "ocpp16_SendLocalList")
	list := send.Properties["localAuthorizationList"]

	if list.Type != "array" || list.Items == nil ||
		!slices.Equal(list.Items.Required, []string{"idTag"}) ||
		list.Items.Properties["idTagInfo"].Type != "object" {
		t.Errorf("SendLocalList: localAuthorizationList = %+v", list)
	}
}

// An enumeration has every value of the spec, and not UNSPECIFIED.
func TestTools_enumeration(t *testing.T) {
	t.Parallel()

	got := input(t, "ocpp16_Reset").Properties["type"].Enum
	want := []string{"RESET_TYPE_HARD", "RESET_TYPE_SOFT"}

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
		"GetOperator", "GetStation", "ListOperators", "ListStations",
		"ocpp16_GetChargePoint",
		"ocpp16_GetTransaction", "ocpp16_ListTransactions",
		"ocpp201_GetChargingStation", "ocpp201_GetTransaction",
		"ocpp201_ListTransactions", "ocpp201_ListVariables",
		"ocpp21_GetChargingStation", "ocpp21_GetTransaction",
		"ocpp21_ListTransactions", "ocpp21_ListVariables",
	}
	if !slices.Equal(got, want) {
		t.Errorf("read-only tools = %v, want %v", got, want)
	}
}
