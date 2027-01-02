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
	"unicode/utf8"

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
	// firstSecond and lastSecond are the limits of a Timestamp:
	// 0001-01-01T00:00:00Z and 9999-12-31T23:59:59Z.
	firstSecond = -62135596800
	lastSecond  = 253402300799
	// untilSecond is as long as a dateTime before its second.
	untilSecond = "2016-12-31T23:59:"
	// leapSecond is the second of a leap second, and lastOfMinute the one
	// before it.
	leapSecond   = "60"
	lastOfMinute = "59"
	// useLocalTime is the field of a ChargingScheduleType that makes its
	// dateTime fields local times of the Charging Station.
	useLocalTime = "useLocalTime"
	// firstDay is the first day of a month.
	firstDay = 1
)

var (
	errUnknown  = errors.New("the message has no such field")
	errRequired = errors.New("required, and not given")
	errNull     = errors.New("null is not a value")
	errDecimal  = errors.New("not a number")
	errDateTime = errors.New("not a dateTime")
	// A leap second is the last one of a month in UTC (RFC 3339, section 5.7).
	errLeapSecond = errors.New("second 60 is not at the end of a month")
	errUTF8       = errors.New("not UTF-8")
	errObject     = errors.New("not a JSON object")
	errSecond     = errors.New("the message has another field in its place")
	errEmpty      = errors.New("a list without items: leave the field out")
)

// strictDateTime is the date-time of RFC 3339, section 5.6. The package time
// takes a comma, an hour of one digit and an offset of a day too.
var strictDateTime = regexp.MustCompile(
	`^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?)` +
		`(Z|[+-]([01]\d|2[0-3]):[0-5]\d)$`,
)

// Unmarshal sets message from JSON in the form of the spec. It clears the
// message first. The error is an [*Error].
//
// It is strict with a request of a caller, and it takes the other messages as a
// station sent them. The package documentation has the differences.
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

	source := reader{ofCaller: isCall(reflected.Descriptor())}

	err := source.check(text)
	if err == nil {
		err = source.fromObject(text, reflected)
	}

	var inner *Error
	if err == nil || errors.As(err, &inner) {
		return err
	}

	return &Error{Field: "", err: err}
}

// reader sets the fields of one message.
type reader struct {
	// ofCaller tells that the message is a request of a caller of an API. Any
	// other message comes from a station, and the message library of its OCPP
	// version accepted it.
	ofCaller bool
}

// check returns an error when text is not UTF-8. A request of a caller can have
// no other fault of the text either; in another message, such a fault must not
// hide what a station said.
func (r reader) check(text []byte) error {
	if r.ofCaller {
		return checkText(text)
	}

	if !utf8.Valid(text) {
		return errUTF8
	}

	return nil
}

func (r reader) fromObject(
	text json.RawMessage,
	message protoreflect.Message,
) error {
	var object map[string]json.RawMessage

	err := json.Unmarshal(text, &object)
	if err != nil || object == nil {
		return errObject
	}

	fields := message.Descriptor().Fields()

	if string(object[useLocalTime]) == "true" {
		r.dropOffsets(fields, object)
	}

	for _, name := range slices.Sorted(maps.Keys(object)) {
		err = r.setMember(message, fields.ByJSONName(name), object[name])
		if err != nil {
			return inField(name, err)
		}
	}

	return r.checkRequired(fields, object)
}

// dropOffsets writes the dateTime fields of the object as local times: "When
// true, disregard time zone offset in dateTime fields of ChargingScheduleType"
// (OCPP 2.1 Part 2, Datatypes, section 2.19). A Timestamp has no offset, so it
// holds the hour of the text.
func (r reader) dropOffsets(
	fields protoreflect.FieldDescriptors,
	object map[string]json.RawMessage,
) {
	for name, text := range object {
		field := fields.ByJSONName(name)
		if field != nil && field.Kind() == protoreflect.MessageKind &&
			field.Message().FullName() == timestamp {
			object[name] = r.withoutOffset(text)
		}
	}
}

// withoutOffset returns a dateTime without its offset. A text that is no
// dateTime with its offset stays as it is, so that the reader refuses it.
func (r reader) withoutOffset(text json.RawMessage) json.RawMessage {
	value, err := scalar[string](text)
	value = strings.ToUpper(value)

	if err != nil || !strictDateTime.MatchString(value) {
		return text
	}

	_, err = r.parse(value)
	if err != nil {
		return text
	}

	return json.RawMessage(strconv.Quote(localTime(value)))
}

// localTime returns the dateTime value without its offset. The end of a month
// in UTC is another minute in most local times. A leap second there becomes
// second 59.
func localTime(value string) string {
	local := strictDateTime.ReplaceAllString(value, "${1}Z")

	_, err := parseMoment(local)
	if err != nil {
		start, rest := local[:len(untilSecond)], local[len(untilSecond):]
		local = start + lastOfMinute + strings.TrimPrefix(rest, leapSecond)
	}

	return local
}

// setMember sets the field to the value in text. field is nil when the message
// has none of that name.
func (r reader) setMember(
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

	return r.setField(message, field, text)
}

// checkRequired returns an error when the object has no value for a required
// field. A decimal can have none in the event of a station that was deleted.
func (r reader) checkRequired(
	fields protoreflect.FieldDescriptors,
	object map[string]json.RawMessage,
) error {
	for index := range fields.Len() {
		field := fields.Get(index)
		if !isRequired(field) ||
			!r.ofCaller && specoption.IsDecimal(field) {
			continue
		}

		_, given := object[field.JSONName()]
		if !given {
			return &Error{Field: field.JSONName(), err: errRequired}
		}
	}

	return nil
}

func (r reader) setField(
	message protoreflect.Message,
	field protoreflect.FieldDescriptor,
	text json.RawMessage,
) error {
	if field.IsList() {
		return r.setList(message.Mutable(field).List(), field, text)
	}

	value, err := r.fromValue(message.NewField(field), field, text)
	if err != nil {
		return err
	}

	message.Set(field, value)

	return nil
}

func (r reader) setList(
	list protoreflect.List,
	field protoreflect.FieldDescriptor,
	text json.RawMessage,
) error {
	items, err := scalar[[]json.RawMessage](text)
	if err != nil {
		return err
	}

	if r.ofCaller && len(items) == none && !specoption.MayBeEmpty(field) {
		return errEmpty
	}

	for index, item := range items {
		value, err := r.fromValue(list.NewElement(), field, item)
		if err != nil {
			return inItem(index, err)
		}

		list.Append(value)
	}

	return nil
}

// fromValue returns the value in text. empty is a new value of the field.
func (r reader) fromValue(
	empty protoreflect.Value,
	field protoreflect.FieldDescriptor,
	text json.RawMessage,
) (protoreflect.Value, error) {
	switch field.Kind() { //nolint:exhaustive // the kinds of the protos
	case protoreflect.MessageKind:
		if field.Message().FullName() == timestamp {
			return r.fromDateTime(text)
		}

		return empty, r.fromObject(text, empty.Message())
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
func (r reader) fromDateTime(
	text json.RawMessage,
) (protoreflect.Value, error) {
	value, err := scalar[string](text)
	if err != nil {
		return protoreflect.Value{}, err
	}

	value = strings.ToUpper(value)
	if !strictDateTime.MatchString(value) {
		return protoreflect.Value{}, errDateTime
	}

	moment, err := r.parse(value)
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

// parse returns the time of a dateTime that has the form of strictDateTime.
func (r reader) parse(value string) (time.Time, error) {
	if r.ofCaller {
		return parseCaller(value)
	}

	return parseMoment(value)
}

// parseCaller returns the time of a caller, which must be exact.
func parseCaller(value string) (time.Time, error) {
	//nolint:wrapcheck // the caller wraps it.
	return time.Parse(time.RFC3339, value)
}

// parseMoment returns the time of a station. A time that a Timestamp cannot
// hold is the nearest one.
func parseMoment(value string) (time.Time, error) {
	// strictDateTime puts the second at a fixed place.
	start, rest := value[:len(untilSecond)], value[len(untilSecond):]
	if after, isLeap := strings.CutPrefix(rest, leapSecond); isLeap {
		return parseLeapSecond(start + lastOfMinute + after)
	}

	moment, err := parseCaller(value)

	return inRange(moment), err
}

// parseLeapSecond returns the time one second after before. It must be the
// start of a month: second 60 exists only "at the end of months in which a leap
// second occurs" (RFC 3339, section 5.7). A Timestamp has no such second, so
// the start of the next one takes its place. A fraction would put it after
// times that follow it.
func parseLeapSecond(before string) (time.Time, error) {
	moment, err := parseCaller(before)
	if err != nil {
		return moment, err
	}

	next := moment.UTC().Truncate(time.Second).Add(time.Second)
	if next.Day() != firstDay || next.Hour() != none || next.Minute() != none {
		return moment, errLeapSecond
	}

	return inRange(next), nil
}

// inRange returns the time nearest to moment that a Timestamp can hold. RFC
// 3339 has the year 0000, and an offset can lead to the year 10000.
func inRange(moment time.Time) time.Time {
	switch second := moment.Unix(); {
	case second < firstSecond:
		return time.Unix(firstSecond, none)
	case second > lastSecond:
		return time.Unix(lastSecond, none)
	default:
		return moment
	}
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
