package main

import (
	"errors"
	"strings"

	// The protos of every path of the REST API.
	_ "github.com/evcorehq/ocppapi/admin"
	_ "github.com/evcorehq/ocppapi/command"
	_ "github.com/evcorehq/ocppapi/data"
	_ "github.com/evcorehq/ocppapi/events"
	"github.com/evcorehq/ocppapi/internal/specoption"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

// errSchema is the error of a schema of this module that no proto describes.
var errSchema = errors.New("no message or enumeration has the name")

const (
	// ownPrefix starts the proto names of this module.
	ownPrefix = "ocppapi."
	// bodySuffix ends the name of the schema of a body. The generator writes
	// one for each request with a field in its path.
	bodySuffix = "Body"
	// line starts the line of a value in the description of an enumeration.
	line = "\n - "
	// afterName follows the name of a value in such a line.
	afterName = ": "
	// description, enumeration and dataType are keywords of a schema.
	description = "description"
	enumeration = "enum"
	dataType    = "type"
)

// writeAsSpec changes a schema of the generator, which describes the JSON of
// Protocol Buffers, into one of the JSON that package specjson writes.
func writeAsSpec(name string, schema map[string]any) error {
	if !strings.HasPrefix(name, ownPrefix) {
		return nil
	}

	switch found := find(name).(type) {
	case protoreflect.EnumDescriptor:
		writeEnum(found, schema)
	case protoreflect.MessageDescriptor:
		writeFields(found, schema)
	default:
		return errSchema
	}

	return nil
}

// find returns the enumeration or the message that a schema describes. It is
// nil when the program does not link the proto.
//
//nolint:ireturn // the kind depends on the name
func find(name string) protoreflect.Descriptor {
	action, isBody := strings.CutSuffix(name, bodySuffix)
	if isBody {
		name = action
	}

	found, err := protoregistry.GlobalFiles.FindDescriptorByName(
		protoreflect.FullName(name),
	)
	if err != nil {
		return nil
	}

	method, isMethod := found.(protoreflect.MethodDescriptor)
	if isMethod {
		return method.Input()
	}

	return found
}

// writeEnum gives an enumeration the values of the spec. It has no default
// value: a field without a value is left out.
func writeEnum(enum protoreflect.EnumDescriptor, schema map[string]any) {
	const unspecified = 0

	values := []string{}

	for index := range enum.Values().Len() {
		value := enum.Values().Get(index)
		if value.Number() != unspecified {
			values = append(values, specoption.Text(value))
		}
	}

	schema[enumeration] = values

	// An enumeration without a comment has no description.
	text, isText := schema[description].(string)
	if isText {
		schema[description] = describe(enum, text)
	}

	delete(schema, "default")
}

// describe returns the description of an enumeration with the values of the
// spec, and without the line of UNSPECIFIED. The generator writes the comment
// of the enumeration, if it has one, and a line for each value.
func describe(enum protoreflect.EnumDescriptor, text string) string {
	const (
		unspecified = 0
		// start makes the first line one like the others.
		start = "\n "
	)

	comment, list, isList := strings.Cut(start+text, line)
	if !isList {
		return text
	}

	lines := []string{comment}

	for item := range strings.SplitSeq(list, line) {
		name, rest, _ := strings.Cut(item, afterName)

		value := enum.Values().ByName(protoreflect.Name(name))
		if value == nil {
			lines = append(lines, item)

			continue
		}

		if value.Number() != unspecified {
			lines = append(lines, specoption.Text(value)+afterName+rest)
		}
	}

	return strings.TrimSpace(strings.Join(lines, line))
}

// writeFields gives the fields with an encoding the type of their JSON value.
func writeFields(
	message protoreflect.MessageDescriptor,
	schema map[string]any,
) {
	properties, hasFields := schema["properties"].(map[string]any)
	if !hasFields {
		return
	}

	for name, value := range properties {
		field := message.Fields().ByJSONName(name)

		property, isSchema := value.(map[string]any)
		if field != nil && isSchema {
			writeField(field, property)
		}
	}
}

func writeField(field protoreflect.FieldDescriptor, property map[string]any) {
	// The least length of a list of the spec.
	const oneItem = 1

	if field.IsList() && !specoption.MayBeEmpty(field) {
		property["minItems"] = oneItem
	}

	switch {
	case specoption.IsDecimal(field):
		property[dataType] = "number"
	case specoption.IsJSON(field):
		// No type: any JSON value.
		delete(property, dataType)
	default:
		return
	}

	for _, keyword := range []string{"title", description} {
		text, found := property[keyword].(string)
		if found {
			property[keyword] = specoption.AsValue(text)
		}
	}
}
