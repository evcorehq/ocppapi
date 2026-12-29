// Package specoption reads the options with which the protos say what the spec
// writes: spec_value of an enumeration value, and encoding of a string field.
//
// Each OCPP version declares its options with its own number. An option is
// known only when the program links the types package that declares it, so this
// package does.
package specoption

import (
	"regexp"

	// The packages declare the options.
	_ "github.com/evcorehq/ocppapi/ocpp16/types"
	_ "github.com/evcorehq/ocppapi/ocpp201/types"
	_ "github.com/evcorehq/ocppapi/ocpp21/types"
	"google.golang.org/protobuf/reflect/protoreflect"
)

const (
	// specValue and encoding are the names of the options.
	specValue protoreflect.Name = "spec_value"
	encoding  protoreflect.Name = "encoding"
)

// The numbers of the enumeration Encoding, the same in OCPP 2.0.1 and 2.1.
const (
	plain   protoreflect.EnumNumber = 0
	decimal protoreflect.EnumNumber = 1
	anyJSON protoreflect.EnumNumber = 2
)

// asText matches how the comments of the protos say that a field holds the text
// of a JSON value. A line break may be inside it.
var asText = regexp.MustCompile(`, as JSON\s+text`)

// Value returns the text of an enumeration value in the spec. It reports false
// for UNSPECIFIED, and for an enumeration that is not of the spec.
func Value(value protoreflect.EnumValueDescriptor) (string, bool) {
	content, found := option(value, specValue)
	if !found {
		return "", false
	}

	return content.String(), true
}

// Text returns the text of an enumeration value in the JSON of the spec: the
// value of the spec, or the proto name of a value outside it.
func Text(value protoreflect.EnumValueDescriptor) string {
	text, found := Value(value)
	if !found {
		return string(value.Name())
	}

	return text
}

// AsValue returns the comment of a field for which IsJSON is true without the
// words that say that its value is a text. In the JSON of the spec, the field
// holds the value itself.
func AsValue(comment string) string {
	return asText.ReplaceAllString(comment, "")
}

// IsDecimal reports whether the string field holds the text of a decimal.
func IsDecimal(field protoreflect.FieldDescriptor) bool {
	return encodingOf(field) == decimal
}

// IsJSON reports whether the string field holds the text of a JSON value.
func IsJSON(field protoreflect.FieldDescriptor) bool {
	return encodingOf(field) == anyJSON
}

func encodingOf(field protoreflect.FieldDescriptor) protoreflect.EnumNumber {
	value, found := option(field, encoding)
	if !found {
		return plain
	}

	return value.Enum()
}

// option returns the option of a descriptor with the name.
func option(
	descriptor protoreflect.Descriptor,
	name protoreflect.Name,
) (protoreflect.Value, bool) {
	var (
		result protoreflect.Value
		found  bool
	)

	descriptor.Options().ProtoReflect().Range(func(
		field protoreflect.FieldDescriptor,
		value protoreflect.Value,
	) bool {
		if field.IsExtension() && field.Name() == name {
			result, found = value, true
		}

		return !found
	})

	return result, found
}
