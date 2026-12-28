//go:build !functional && !integration

package main

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/ocppapi/gateway"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/pluginpb"
)

// newPlugin returns a run of the plugin for the gateway contract. change may
// alter the proto first.
func newPlugin(
	t *testing.T, change func(*descriptorpb.FileDescriptorProto),
) *protogen.Plugin {
	t.Helper()

	file := protodesc.ToFileDescriptorProto(
		gateway.File_ocppapi_gateway_v1_gateway_proto,
	)
	change(file)

	//nolint:exhaustruct_v5 // the plugin has no parameter
	request := &pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{file.GetName()},
		ProtoFile: []*descriptorpb.FileDescriptorProto{
			protodesc.ToFileDescriptorProto(
				timestamppb.File_google_protobuf_timestamp_proto,
			),
			file,
		},
	}

	var options protogen.Options

	result, err := options.New(request)
	if err != nil {
		t.Fatal(err)
	}

	return result
}

// unchanged leaves the proto as it is.
func unchanged(*descriptorpb.FileDescriptorProto) {}

// run returns the document that the plugin writes for the gateway contract.
func run(t *testing.T) (document, string) {
	t.Helper()

	plugin := newPlugin(t, unchanged)

	err := generate(plugin)
	if err != nil {
		t.Fatal(err)
	}

	const first = 0

	text := plugin.Response().GetFile()[first].GetContent()

	var result document

	err = json.Unmarshal([]byte(text), &result)
	if err != nil {
		t.Fatal(err)
	}

	return result, text
}

// Every reference of the document has a target, and every message a schema.
func TestGenerate_schemas(t *testing.T) {
	t.Parallel()

	result, text := run(t)
	schemas := result.Components.Schemas

	messages := gateway.File_ocppapi_gateway_v1_gateway_proto.Messages()
	if len(schemas) != messages.Len() {
		t.Errorf("%d schemas for %d messages", len(schemas), messages.Len())
	}

	const mark = `"#/components/schemas/`

	_, rest, found := strings.Cut(text, mark)
	for found {
		name, _, _ := strings.Cut(rest, `"`)
		if schemas[name] == nil {
			t.Errorf("no schema %s", name)
		}

		_, rest, found = strings.Cut(rest, mark)
	}
}

func TestGenerate_fields(t *testing.T) {
	t.Parallel()

	result, _ := run(t)
	schemas := result.Components.Schemas

	connect := schemas["Connect"].Properties
	if !connect["gateway_id"].Deprecated || connect["tls"].Deprecated {
		t.Error("only gateway_id is deprecated")
	}

	list := connect["subprotocols"]
	if list.Type != "array" || list.Items.Type != typeString {
		t.Errorf("subprotocols = %+v", list)
	}

	if members := len(schemas["CoreInput"].OneOf); members != len(
		schemas["CoreInput"].Properties,
	) {
		t.Errorf("CoreInput has %d members", members)
	}
}

// JSON Schema has no type for bytes, for a time or for the size of a number.
func TestGenerate_formats(t *testing.T) {
	t.Parallel()

	result, _ := run(t)

	frame := result.Components.Schemas["Frame"].Properties
	for name, want := range map[string]string{
		"data": "binary", "number": "uint64", "received_at": "date-time",
	} {
		if frame[name].Format != want {
			t.Errorf("%s: format %q, want %q", name, frame[name].Format, want)
		}
	}
}

// The destinations of base.json are the ones of package gateway.
func TestBase_destinations(t *testing.T) {
	t.Parallel()

	result, _ := run(t)

	var channels map[string]struct {
		Address string `json:"address"`
	}

	err := json.Unmarshal(result.Channels, &channels)
	if err != nil {
		t.Fatal(err)
	}

	for name, want := range map[string]string{
		"core": gateway.CoreDestination,
		"node": gateway.NodeDestination("{gatewayId}", "{bootId}"),
	} {
		if got := channels[name].Address; got != want {
			t.Errorf("%s: address %q, want %q", name, got, want)
		}
	}
}

// A type that the plugin does not know is an error, so it cannot get lost.
func TestGenerate_unsupported(t *testing.T) {
	t.Parallel()

	err := generate(newPlugin(t, func(file *descriptorpb.FileDescriptorProto) {
		for _, message := range file.GetMessageType() {
			setNumbersDouble(message)
		}
	}))
	if !errors.Is(err, errUnsupported) {
		t.Errorf("error = %v", err)
	}
}

// setNumbersDouble gives the fields with the name "number" the type double.
func setNumbersDouble(message *descriptorpb.DescriptorProto) {
	for _, field := range message.GetField() {
		if field.GetName() == "number" {
			field.Type = descriptorpb.FieldDescriptorProto_TYPE_DOUBLE.Enum()
		}
	}
}

func TestText(t *testing.T) {
	t.Parallel()

	const want = "One line.\n\nAnother."

	if got := text(" One\n line.\n\n Another.\n"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
