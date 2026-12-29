// Command protoc-gen-mcp is a protoc plugin that writes the tool definitions
// of package mcp, as the file tools.json: one tool for each unary RPC of the
// protos it gets. See package mcp for the rules.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/evcorehq/ocppapi/internal/specoption"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/pluginpb"
)

const (
	// unspecified is the number of UNSPECIFIED in every enumeration.
	unspecified = 0
	// outputFile is the name of the file that the plugin writes.
	outputFile = "tools.json"
	// requiredMark starts the comment of a field that a request must have.
	requiredMark = "Required."
	// commandPackage is in the name of every proto package of a Command API.
	// Its operations reach the station, so none is read-only.
	commandPackage = ".command."
	// typeString is the JSON type of a string, an enumeration and a time.
	typeString = "string"
	// timestamp is the one well-known type that the protos use.
	timestamp protoreflect.FullName = "google.protobuf.Timestamp"
)

// errUnsupported is the error of a field type that the plugin does not know.
var errUnsupported = errors.New("unsupported field type")

// tool is a tool definition, in the form that package mcp reads.
type tool struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	InputSchema *schema `json:"inputSchema"`
	ReadOnly    bool    `json:"readOnly"`
	Method      string  `json:"method"`
}

// schema is a JSON Schema.
type schema struct {
	Type        string             `json:"type,omitempty"`
	Description string             `json:"description,omitempty"`
	Format      string             `json:"format,omitempty"`
	Enum        []string           `json:"enum,omitempty"`
	Items       *schema            `json:"items,omitempty"`
	Properties  map[string]*schema `json:"properties,omitempty"`
	Required    []string           `json:"required,omitempty"`
	// Closed is false for an object: it takes no other property.
	Closed *bool `json:"additionalProperties,omitempty"`
}

// newSchema returns the schema of a JSON type.
func newSchema(jsonType string) *schema {
	//nolint:exhaustruct_v5 // each type sets the keywords that it needs
	return &schema{Type: jsonType}
}

func main() {
	var options protogen.Options

	options.Run(generate)
}

// generate writes the tool definitions of every service of the plugin run.
func generate(plugin *protogen.Plugin) error {
	plugin.SupportedFeatures = uint64(
		pluginpb.CodeGeneratorResponse_FEATURE_PROTO3_OPTIONAL,
	)

	tools := []tool{}

	for _, method := range methods(plugin) {
		definition, err := newTool(method)
		if err != nil {
			return err
		}

		tools = append(tools, definition)
	}

	var text bytes.Buffer

	encoder := json.NewEncoder(&text)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")

	err := encoder.Encode(tools)
	if err != nil {
		return fmt.Errorf("encode the tools: %w", err)
	}

	_, err = plugin.NewGeneratedFile(outputFile, "").Write(text.Bytes())
	if err != nil {
		return fmt.Errorf("write %s: %w", outputFile, err)
	}

	return nil
}

// methods returns the unary methods of the protos, in their order. A tool
// call has one answer, so a stream cannot be a tool.
func methods(plugin *protogen.Plugin) []*protogen.Method {
	var result []*protogen.Method

	for _, service := range services(plugin) {
		for _, method := range service.Methods {
			if !method.Desc.IsStreamingServer() &&
				!method.Desc.IsStreamingClient() {
				result = append(result, method)
			}
		}
	}

	return result
}

// services returns the services of the protos of the run.
func services(plugin *protogen.Plugin) []*protogen.Service {
	var result []*protogen.Service

	for _, file := range plugin.Files {
		if file.Generate {
			result = append(result, file.Services...)
		}
	}

	return result
}

// newTool returns the tool of a method.
func newTool(method *protogen.Method) (tool, error) {
	input, err := messageSchema(method.Input)
	if err != nil {
		return tool{}, err
	}

	service := method.Parent.Desc.FullName()

	return tool{
		Name:        string(method.Desc.Name()),
		Description: text(method.Comments.Leading),
		InputSchema: input,
		ReadOnly:    readOnly(method),
		Method:      fmt.Sprintf("/%s/%s", service, method.Desc.Name()),
	}, nil
}

// readOnly reports whether the method changes nothing. The protos name such
// a method Get or List.
func readOnly(method *protogen.Method) bool {
	name := string(method.Desc.Name())

	return !strings.Contains(string(method.Desc.FullName()), commandPackage) &&
		(strings.HasPrefix(name, "Get") || strings.HasPrefix(name, "List"))
}

// messageSchema returns the schema of the JSON form of a message.
func messageSchema(message *protogen.Message) (*schema, error) {
	closed := false
	result := newSchema("object")
	result.Properties = map[string]*schema{}
	result.Closed = &closed

	for _, field := range message.Fields {
		property, err := fieldSchema(field)
		if err != nil {
			return nil, err
		}

		name := field.Desc.JSONName()
		result.Properties[name] = property

		if strings.HasPrefix(property.Description, requiredMark) {
			result.Required = append(result.Required, name)
		}
	}

	return result, nil
}

// fieldSchema returns the schema of a field, with its comment.
func fieldSchema(field *protogen.Field) (*schema, error) {
	result, err := valueSchema(field)
	if err != nil {
		return nil, err
	}

	if field.Desc.IsList() {
		list := newSchema("array")
		list.Items = result
		result = list
	}

	result.Description = text(field.Comments.Leading)

	return result, nil
}

// valueSchema returns the schema of one value of a field.
func valueSchema(field *protogen.Field) (*schema, error) {
	switch {
	case field.Desc.IsMap():
		return nil, unsupported(field)
	case specoption.IsDecimal(field.Desc):
		return newSchema("number"), nil
	case specoption.IsJSON(field.Desc):
		// No type: any JSON value.
		return newSchema(""), nil
	default:
		return kindSchema(field)
	}
}

// kindSchema returns the schema of a value without an encoding.
//
//nolint:exhaustive // no proto uses the other kinds
func kindSchema(field *protogen.Field) (*schema, error) {
	switch field.Desc.Kind() {
	case protoreflect.StringKind:
		return newSchema(typeString), nil
	case protoreflect.BoolKind:
		return newSchema("boolean"), nil
	case protoreflect.Int32Kind, protoreflect.Uint32Kind:
		return newSchema("integer"), nil
	case protoreflect.EnumKind:
		result := newSchema(typeString)
		result.Enum = enumNames(field.Enum)

		return result, nil
	case protoreflect.MessageKind:
		if field.Message.Desc.FullName() != timestamp {
			return messageSchema(field.Message)
		}

		result := newSchema(typeString)
		result.Format = "date-time"

		return result, nil
	default:
		return nil, unsupported(field)
	}
}

// enumNames returns the values as the JSON of package specjson has them: those
// of the spec, and the proto names outside it. It leaves out UNSPECIFIED, which
// is never a value that a request can need.
func enumNames(enum *protogen.Enum) []string {
	var names []string

	for _, value := range enum.Values {
		if value.Desc.Number() == unspecified {
			continue
		}

		name, found := specoption.Value(value.Desc)
		if !found {
			name = string(value.Desc.Name())
		}

		names = append(names, name)
	}

	return names
}

// unsupported returns the error of a field whose type no proto uses yet.
func unsupported(field *protogen.Field) error {
	return fmt.Errorf("%w: %s", errUnsupported, field.Desc.FullName())
}

// text returns a comment without its line breaks inside a paragraph. In JSON, a
// CustomDataType is an object and not its text.
func text(comment protogen.Comments) string {
	content := strings.ReplaceAll(string(comment), ", as JSON text", "")

	paragraphs := strings.Split(strings.TrimSpace(content), "\n\n")
	for i, paragraph := range paragraphs {
		paragraphs[i] = strings.Join(strings.Fields(paragraph), " ")
	}

	return strings.Join(paragraphs, "\n\n")
}
