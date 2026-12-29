package specjson

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/evcorehq/ocppapi/internal/specoption"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var (
	errEnum = errors.New("not a value of the enumeration")
	errKind = errors.New("no JSON form for the type")
	errJSON = errors.New("not a JSON value")
)

// failed names the package in an error.
func failed(err error) error {
	return fmt.Errorf("specjson: %w", err)
}

// Marshal returns the message as JSON, in the form of the spec. It leaves out a
// field that is not set and an enumeration value UNSPECIFIED. A required
// integer, text or boolean is always there. So is a list outside the messages
// of the spec, such as a page of transactions.
//
// A required decimal that is empty has no value, so Marshal leaves it out. An
// event of a station that was deleted has such decimals.
//
// The error names a value that the JSON of the spec cannot hold, for example a
// decimal that is no number.
func Marshal(message proto.Message) ([]byte, error) {
	reflected := message.ProtoReflect()

	if !isSpec(reflected.Descriptor()) {
		options := new(protojson.MarshalOptions)
		options.EmitDefaultValues = true

		encoded, err := options.Marshal(message)
		if err != nil {
			return nil, failed(err)
		}

		return encoded, nil
	}

	object, err := toObject(reflected)
	if err != nil {
		return nil, failed(err)
	}

	var text bytes.Buffer

	// The text of a station stays as it is: no escape of "<" and "&".
	encoder := json.NewEncoder(&text)
	encoder.SetEscapeHTML(false)

	err = encoder.Encode(object)
	if err != nil {
		return nil, failed(err)
	}

	return bytes.TrimSuffix(text.Bytes(), []byte("\n")), nil
}

func toObject(message protoreflect.Message) (map[string]any, error) {
	object := make(map[string]any)
	fields := message.Descriptor().Fields()

	for index := range fields.Len() {
		field := fields.Get(index)
		if omitted(message, field) {
			continue
		}

		value, err := toField(message.Get(field), field)
		if err != nil {
			return nil, inField(field.JSONName(), err)
		}

		object[field.JSONName()] = value
	}

	return object, nil
}

// omitted reports whether the JSON leaves out the field.
func omitted(
	message protoreflect.Message,
	field protoreflect.FieldDescriptor,
) bool {
	if message.Has(field) {
		return false
	}

	if !field.IsList() {
		return mayOmit(field) || specoption.IsDecimal(field)
	}

	// The lists of the spec have at least one item when they are there.
	return specoption.IsOfVersion(message.Descriptor())
}

func toField(
	value protoreflect.Value,
	field protoreflect.FieldDescriptor,
) (any, error) {
	if !field.IsList() {
		return toValue(value, field)
	}

	list := value.List()
	items := make([]any, list.Len())

	for index := range items {
		item, err := toValue(list.Get(index), field)
		if err != nil {
			return nil, inItem(index, err)
		}

		items[index] = item
	}

	return items, nil
}

// toValue returns one value as json.Marshal takes it.
func toValue(
	value protoreflect.Value,
	field protoreflect.FieldDescriptor,
) (any, error) {
	switch field.Kind() { //nolint:exhaustive // the kinds of the protos
	case protoreflect.MessageKind:
		return toMessage(value.Message())
	case protoreflect.EnumKind:
		return toEnum(field.Enum(), value.Enum())
	case protoreflect.StringKind:
		return toText(value.String(), field)
	case protoreflect.BoolKind, protoreflect.Int32Kind,
		protoreflect.Uint32Kind:
		return value.Interface(), nil
	default:
		return nil, fmt.Errorf("%w %s", errKind, field.Kind())
	}
}

func toMessage(message protoreflect.Message) (any, error) {
	if stamp, ok := message.Interface().(*timestamppb.Timestamp); ok {
		err := stamp.CheckValid()
		if err != nil {
			return nil, fmt.Errorf("%w: %w", errDateTime, err)
		}

		return stamp.AsTime().Format(time.RFC3339Nano), nil
	}

	return toObject(message)
}

func toText(text string, field protoreflect.FieldDescriptor) (any, error) {
	switch {
	case specoption.IsDecimal(field):
		if !isNumber([]byte(text)) {
			return nil, errDecimal
		}
	case specoption.IsJSON(field):
		if !json.Valid([]byte(text)) || !utf8.ValidString(text) {
			return nil, errJSON
		}
	default:
		return text, nil
	}

	return json.RawMessage(text), nil
}

// isNumber reports whether the text is a number of JSON.
func isNumber(text []byte) bool {
	const first = 0

	return json.Valid(text) &&
		(text[first] == '-' || (text[first] >= '0' && text[first] <= '9'))
}

func toEnum(
	enum protoreflect.EnumDescriptor,
	number protoreflect.EnumNumber,
) (string, error) {
	value := enum.Values().ByNumber(number)
	if value == nil || number == unspecified {
		return "", fmt.Errorf("%w: %d", errEnum, number)
	}

	return specoption.Text(value), nil
}
