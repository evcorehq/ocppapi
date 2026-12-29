// Command protoc-gen-asyncapi is a protoc plugin that writes the AsyncAPI
// document of the gateway contract, as the file ocppapi.json.
//
// The file base.json holds what the proto cannot say: the destinations and the
// keys on the queue. The plugin adds the schema of every message of the proto
// package ocppapi.gateway.v1, with its comments.
package main

import (
	_ "embed" // The document is part of the program.
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocppapi/internal/plugin"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

const (
	// contract is the proto package of the gateway contract.
	contract protoreflect.FullName = "ocppapi.gateway.v1"
	// outputFile is the name of the file that the plugin writes.
	outputFile = "ocppapi.json"
	// typeString is the JSON type of a string, bytes and a time.
	typeString = "string"
	// typeInteger is the JSON type of a whole number.
	typeInteger = "integer"
	// timestamp is the one well-known type that the proto uses.
	timestamp protoreflect.FullName = "google.protobuf.Timestamp"
)

// base is the document without the schemas.
//
//go:embed base.json
var base []byte

// document is an AsyncAPI document. The plugin only adds the schemas.
type document struct {
	AsyncAPI           string          `json:"asyncapi"`
	Info               json.RawMessage `json:"info"`
	DefaultContentType string          `json:"defaultContentType"`
	Channels           json.RawMessage `json:"channels"`
	Operations         json.RawMessage `json:"operations"`
	Components         components      `json:"components"`
}

// components holds what the rest of the document refers to.
type components struct {
	Messages json.RawMessage    `json:"messages"`
	Schemas  map[string]*schema `json:"schemas"`
}

// schema is a JSON Schema.
type schema struct {
	Reference   string             `json:"$ref,omitempty"`
	Type        string             `json:"type,omitempty"`
	Format      string             `json:"format,omitempty"`
	Description string             `json:"description,omitempty"`
	Deprecated  bool               `json:"deprecated,omitempty"`
	Items       *schema            `json:"items,omitempty"`
	Properties  map[string]*schema `json:"properties,omitempty"`
	// OneOf has one entry for each member of a oneof of the proto.
	OneOf []member `json:"oneOf,omitempty"`
}

// member says that the message has this field.
type member struct {
	Required []string `json:"required"`
}

func main() {
	var options protogen.Options

	options.Run(generate)
}

// generate writes the document of the gateway contract.
func generate(run *protogen.Plugin) error {
	run.SupportedFeatures = uint64(
		pluginpb.CodeGeneratorResponse_FEATURE_PROTO3_OPTIONAL,
	)

	var result document

	err := json.Unmarshal(base, &result)
	if err != nil {
		return fmt.Errorf("decode base.json: %w", err)
	}

	result.Components.Schemas = map[string]*schema{}

	for _, message := range messages(run) {
		definition, err := messageSchema(message)
		if err != nil {
			return err
		}

		result.Components.Schemas[string(message.Desc.Name())] = definition
	}

	//nolint:wrapcheck // the error names the file
	return plugin.WriteJSON(run, outputFile, result)
}

// messages returns the messages of the gateway contract.
func messages(run *protogen.Plugin) []*protogen.Message {
	var result []*protogen.Message

	for _, file := range run.Files {
		if file.Generate && file.Desc.Package() == contract {
			result = append(result, file.Messages...)
		}
	}

	return result
}

// messageSchema returns the schema of a message.
func messageSchema(message *protogen.Message) (*schema, error) {
	result := newSchema("object")
	result.Description = plugin.Text(message.Comments.Leading)
	result.Properties = map[string]*schema{}

	for _, field := range message.Fields {
		property, err := fieldSchema(field)
		if err != nil {
			return nil, err
		}

		name := string(field.Desc.Name())
		result.Properties[name] = property

		if field.Oneof != nil {
			result.OneOf = append(
				result.OneOf, member{Required: []string{name}},
			)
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

	result.Description = plugin.Text(field.Comments.Leading)

	options, found := field.Desc.Options().(*descriptorpb.FieldOptions)
	result.Deprecated = found && options.GetDeprecated()

	return result, nil
}

// valueSchema returns the schema of one value of a field.
func valueSchema(field *protogen.Field) (*schema, error) {
	//nolint:exhaustive // the default case refuses every other kind
	switch field.Desc.Kind() {
	case protoreflect.StringKind:
		return newSchema(typeString), nil
	case protoreflect.BytesKind:
		return formatted(typeString, "binary"), nil
	case protoreflect.BoolKind:
		return newSchema("boolean"), nil
	case protoreflect.Uint32Kind:
		return formatted(typeInteger, "uint32"), nil
	case protoreflect.Uint64Kind:
		return formatted(typeInteger, "uint64"), nil
	case protoreflect.MessageKind:
		return reference(field)
	default:
		//nolint:wrapcheck // it names the field
		return nil, plugin.Unsupported(field)
	}
}

// reference returns the schema of a field that holds a message.
func reference(field *protogen.Field) (*schema, error) {
	message := field.Message.Desc

	switch {
	case message.FullName() == timestamp:
		return formatted(typeString, "date-time"), nil
	case message.ParentFile().Package() != contract:
		//nolint:wrapcheck // it names the field
		return nil, plugin.Unsupported(field)
	default:
		result := newSchema("")
		result.Reference = "#/components/schemas/" + string(message.Name())

		return result, nil
	}
}

// newSchema returns the schema of a JSON type.
func newSchema(jsonType string) *schema {
	//nolint:exhaustruct_v5 // each type sets the keywords that it needs
	return &schema{Type: jsonType}
}

// formatted returns the schema of a JSON type with a format.
func formatted(jsonType, format string) *schema {
	result := newSchema(jsonType)
	result.Format = format

	return result
}
