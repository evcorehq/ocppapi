package main

import (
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

const (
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
func writeAsSpec(name string, schema map[string]any) {
	switch found := find(name).(type) {
	case protoreflect.EnumDescriptor:
		writeEnum(found, schema)
	case protoreflect.MessageDescriptor:
		writeFields(found, schema)
	default:
	}
}

// find returns the enumeration or the message that a schema describes. It is
// nil for a schema of another module.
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
	const first = 1

	text, described := schema[description].(string)
	if !described {
		text = ""
	}

	values := []string{}

	for index := first; index < enum.Values().Len(); index++ {
		value := enum.Values().Get(index)

		spec, found := specoption.Value(value)
		if !found {
			spec = string(value.Name())
		}

		values = append(values, spec)
		text = strings.Replace(
			text,
			line+string(value.Name())+afterName,
			line+spec+afterName,
			first,
		)
	}

	schema[enumeration] = values
	schema[description] = withoutUnspecified(enum, text)

	delete(schema, "default")
}

// withoutUnspecified returns the description of an enumeration without the line
// of the value for "no value".
func withoutUnspecified(enum protoreflect.EnumDescriptor, text string) string {
	const first = 0

	start := line + string(enum.Values().Get(first).Name()) + afterName

	before, after, found := strings.Cut(text, start)
	if !found {
		return text
	}

	_, rest, more := strings.Cut(after, line)
	if !more {
		return before
	}

	return before + line + rest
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
	if specoption.IsDecimal(field) {
		property[dataType] = "number"
	}

	if !specoption.IsJSON(field) {
		return
	}

	// No type: any JSON value.
	delete(property, dataType)

	for _, keyword := range []string{"title", description} {
		text, found := property[keyword].(string)
		if found {
			property[keyword] = strings.ReplaceAll(text, ", as JSON text", "")
		}
	}
}
