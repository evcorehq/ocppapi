package specjson

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/evcorehq/ocppapi/internal/specoption"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	// none is the length of an empty list.
	none = 0
	// zero is the digit that changes no value at the ends of a number.
	zero = "0"
	// maxDigits is the length of the largest uint32.
	maxDigits = 10
)

var (
	errUnknown  = errors.New("the message has no such field")
	errRequired = errors.New("required, and not given")
	errNull     = errors.New("null is not a value")
	errDecimal  = errors.New("not a number")
	errDateTime = errors.New("not a dateTime")
	errUTF8     = errors.New("not UTF-8")
	errObject   = errors.New("not a JSON object")
	errSecond   = errors.New("the message has another field in its place")
	errEmpty    = errors.New("a list without items: leave the field out")
)

// strictDateTime is the date-time of RFC 3339, section 5.6. The package time
// takes a comma, an hour of one digit and an offset of a day too.
var strictDateTime = regexp.MustCompile(
	`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?` +
		`(Z|[+-]([01]\d|2[0-3]):[0-5]\d)$`,
)

// Unmarshal sets message from JSON in the form of the spec. It clears the
// message first. The error is an [*Error].
//
// It does not check the rules of the spec, for example the length of a text:
// the OCPP message libraries do.
func Unmarshal(text []byte, message proto.Message) error {
	reflected := message.ProtoReflect()

	proto.Reset(message)

	if !isSpec(reflected.Descriptor()) {
		err := protojson.Unmarshal(text, message)
		if err != nil {
			return &Error{Field: "", err: err}
		}

		return nil
	}

	err := checkText(text)
	if err == nil {
		err = fromObject(text, reflected)
	}

	var inner *Error
	if err == nil || errors.As(err, &inner) {
		return err
	}

	return &Error{Field: "", err: err}
}

func fromObject(text json.RawMessage, message protoreflect.Message) error {
	var object map[string]json.RawMessage

	err := json.Unmarshal(text, &object)
	if err != nil || object == nil {
		return errObject
	}

	fields := message.Descriptor().Fields()

	for _, name := range slices.Sorted(maps.Keys(object)) {
		err = setMember(message, fields.ByJSONName(name), object[name])
		if err != nil {
			return inField(name, err)
		}
	}

	return checkRequired(fields, object)
}

// setMember sets the field to the value in text. field is nil when the message
// has none of that name.
func setMember(
	message protoreflect.Message,
	field protoreflect.FieldDescriptor,
	text json.RawMessage,
) error {
	if field == nil {
		return errUnknown
	}

	// The message can hold one field of a oneof: the next one would remove
	// the first in silence.
	oneof := field.ContainingOneof()
	if oneof != nil && message.WhichOneof(oneof) != nil {
		return errSecond
	}

	return setField(message, field, text)
}

// checkRequired returns an error when the object has no value for a required
// field.
func checkRequired(
	fields protoreflect.FieldDescriptors,
	object map[string]json.RawMessage,
) error {
	for index := range fields.Len() {
		field := fields.Get(index)
		if !isRequired(field) {
			continue
		}

		_, given := object[field.JSONName()]
		if !given {
			return &Error{Field: field.JSONName(), err: errRequired}
		}
	}

	return nil
}

func setField(
	message protoreflect.Message,
	field protoreflect.FieldDescriptor,
	text json.RawMessage,
) error {
	if field.IsList() {
		return setList(message.Mutable(field).List(), field, text)
	}

	value, err := fromValue(message.NewField(field), field, text)
	if err != nil {
		return err
	}

	message.Set(field, value)

	return nil
}

func setList(
	list protoreflect.List,
	field protoreflect.FieldDescriptor,
	text json.RawMessage,
) error {
	items, err := scalar[[]json.RawMessage](text)
	if err != nil {
		return err
	}

	if len(items) == none && !specoption.MayBeEmpty(field) {
		return errEmpty
	}

	for index, item := range items {
		value, err := fromValue(list.NewElement(), field, item)
		if err != nil {
			return inItem(index, err)
		}

		list.Append(value)
	}

	return nil
}

// fromValue returns the value in text. empty is a new value of the field.
func fromValue(
	empty protoreflect.Value,
	field protoreflect.FieldDescriptor,
	text json.RawMessage,
) (protoreflect.Value, error) {
	switch field.Kind() { //nolint:exhaustive // the kinds of the protos
	case protoreflect.MessageKind:
		if field.Message().FullName() == timestamp {
			return fromDateTime(text)
		}

		return empty, fromObject(text, empty.Message())
	case protoreflect.EnumKind:
		return fromEnum(field.Enum(), text)
	case protoreflect.StringKind:
		return fromText(field, text)
	case protoreflect.BoolKind:
		return valueOf[bool](text)
	case protoreflect.Int32Kind:
		return valueOf[int32](integer(text))
	case protoreflect.Uint32Kind:
		return valueOf[uint32](integer(text))
	default:
		return empty, fmt.Errorf("%w %s", errKind, field.Kind())
	}
}

// scalar returns the T in text.
//
//nolint:ireturn // T is a type of the caller, not an interface
func scalar[T any](text json.RawMessage) (T, error) {
	var value T

	if isNull(text) {
		return value, errNull
	}

	err := json.Unmarshal(text, &value)
	if err != nil {
		return value, fmt.Errorf("decode: %w", err)
	}

	return value, nil
}

// integer returns text without a fraction or an exponent when its value is an
// integer. The schemas of OCPP are JSON Schema draft 6, where 100.0 and 1e2 are
// integers (json-schema-validation-01, section 6.25). Any other text stays as
// it is. It reads the digits, because a float would round them.
func integer(text json.RawMessage) json.RawMessage {
	if !isNumber(text) || !bytes.ContainsAny(text, ".eE") {
		return text
	}

	number, negative := strings.CutPrefix(strings.ToLower(string(text)), "-")
	mantissa, power, _ := strings.Cut(number, "e")
	whole, fraction, _ := strings.Cut(mantissa, ".")

	// The value is 0.digits times ten to the power of point.
	digits := strings.TrimLeft(whole+fraction, zero)
	point := len(digits) - len(fraction)
	digits = strings.TrimRight(digits, zero)

	if digits == "" {
		return json.RawMessage(zero)
	}

	// A power that is no int makes no number that a field can hold.
	exponent, err := strconv.Atoi(cmp.Or(power, zero))

	point += exponent
	if err != nil || point < len(digits) || point > maxDigits {
		return text
	}

	digits += strings.Repeat(zero, point-len(digits))
	if negative {
		digits = "-" + digits
	}

	return json.RawMessage(digits)
}

func isNull(text json.RawMessage) bool {
	return bytes.Equal(text, []byte("null"))
}

// valueOf returns the T in text as the value of a field.
func valueOf[T string | bool | int32 | uint32](
	text json.RawMessage,
) (protoreflect.Value, error) {
	value, err := scalar[T](text)

	return protoreflect.ValueOf(value), err
}

func fromText(
	field protoreflect.FieldDescriptor,
	text json.RawMessage,
) (protoreflect.Value, error) {
	switch {
	case specoption.IsJSON(field):
		return protoreflect.ValueOfString(string(text)), nil
	case !specoption.IsDecimal(field):
		return valueOf[string](text)
	default:
	}

	if !isNumber(text) {
		return protoreflect.Value{}, errDecimal
	}

	return protoreflect.ValueOfString(string(text)), nil
}

// fromDateTime returns the Timestamp of a dateTime (RFC 3339, section 5.6). The
// letters T and Z may be small ones there, which the package time refuses.
func fromDateTime(text json.RawMessage) (protoreflect.Value, error) {
	value, err := scalar[string](text)
	if err != nil {
		return protoreflect.Value{}, err
	}

	value = strings.ToUpper(value)
	if !strictDateTime.MatchString(value) {
		return protoreflect.Value{}, errDateTime
	}

	moment, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return protoreflect.Value{}, fmt.Errorf("%w: %w", errDateTime, err)
	}

	// An offset can move the first or the last day out of the years 1 to 9999.
	stamp := timestamppb.New(moment)

	err = stamp.CheckValid()
	if err != nil {
		return protoreflect.Value{}, fmt.Errorf("%w: %w", errDateTime, err)
	}

	return protoreflect.ValueOfMessage(stamp.ProtoReflect()), nil
}

func fromEnum(
	enum protoreflect.EnumDescriptor,
	text json.RawMessage,
) (protoreflect.Value, error) {
	name, err := scalar[string](text)
	if err != nil {
		return protoreflect.Value{}, err
	}

	for index := range enum.Values().Len() {
		value := enum.Values().Get(index)
		if value.Number() != unspecified && specoption.Text(value) == name {
			return protoreflect.ValueOfEnum(value.Number()), nil
		}
	}

	return protoreflect.Value{}, fmt.Errorf("%w: %q", errEnum, name)
}
