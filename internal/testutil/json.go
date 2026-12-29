package testutil

import (
	"github.com/evcorehq/ocppapi/internal/specoption"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// MinItems returns the least length of a list field: 1, as in every list of the
// spec, or 0 for a list that may be empty.
func MinItems(field protoreflect.FieldDescriptor) int {
	const (
		oneItem = 1
		noItem  = 0
	)

	if specoption.MayBeEmpty(field) {
		return noItem
	}

	return oneItem
}

// JSONType returns the type in JSON Schema of one value of the field, in the
// JSON that package specjson writes. It is empty for a field that takes any
// JSON value.
func JSONType(field protoreflect.FieldDescriptor) string {
	switch {
	case specoption.IsJSON(field):
		return ""
	case specoption.IsDecimal(field):
		return "number"
	default:
	}

	//nolint:exhaustive // the protos use no other kind
	switch field.Kind() {
	case protoreflect.BoolKind:
		return "boolean"
	case protoreflect.Int32Kind, protoreflect.Uint32Kind:
		return "integer"
	case protoreflect.MessageKind:
		if field.Message().FullName() == timestamp {
			return "string"
		}

		return "object"
	default:
		return "string"
	}
}

// EnumValues returns the values of an enumeration in the JSON that package
// specjson writes, without UNSPECIFIED.
func EnumValues(enum protoreflect.EnumDescriptor) []string {
	const unspecified = 0

	var values []string

	for index := range enum.Values().Len() {
		value := enum.Values().Get(index)
		if value.Number() != unspecified {
			values = append(values, specoption.Text(value))
		}
	}

	return values
}
