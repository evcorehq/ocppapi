package translate

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"unicode/utf8"
)

// The reasons of a [FieldError].
var (
	errUnknown  = errors.New("the message has no such field")
	errRequired = errors.New("required, and not given")
	errValue    = errors.New("the version has no such value")
	errText     = errors.New("must be a text")
	errInteger  = errors.New("must be the text of an integer")
	errEVSE     = errors.New("must be 1 or more")
	errOneItem  = errors.New("must have exactly one item")
	// An EVSE of OCPP 1.6 is a connector (section 3.8), so it has one.
	errConnector = errors.New("an EVSE has one connector, the number 1")
	// connectorId 0 is the whole Charge Point (section 5.17).
	errWholeStation = errors.New("evse.id 0 is the station, without connector")
	// CiString20Type (section 7.15).
	errIdTag = errors.New("must have 20 characters or less")
)

const (
	// maxIdTag is the length of an IdToken of OCPP 1.6 (section 7.28).
	maxIdTag = 20
	// firstEVSE is the lowest EVSE id, and the only connector of an EVSE.
	firstEVSE = 1
	// oneItem is the length of a list where OCPP 1.6 takes one value.
	oneItem = 1
	// firstItem is the index of that value.
	firstItem = 0
)

// The bounds of integers that OCPP 1.6 holds in 32 bits.
const (
	base10 = 10
	bits32 = 32
)

// state is what the sources of one request share.
type state struct {
	// err is the first field that OCPP 1.6 cannot express.
	err     error
	omitted []string
}

// source is an object of a request of the API. Each method takes a field out.
// What is left when the rule ends has no place in OCPP 1.6, see done.
type source struct {
	path   string
	values fields
	state  *state
}

// fail keeps the first error.
func (s source) fail(name string, reason error) {
	if s.state.err == nil {
		s.state.err = &FieldError{
			Version: OCPP16, Field: s.path + name, reason: reason,
		}
	}
}

// omit leaves out a field that OCPP 2.1 requires, and notes it.
func (s source) omit(name string) {
	_, given := s.values[name]
	if given {
		delete(s.values, name)
		s.state.omitted = append(s.state.omitted, s.path+name)
	}
}

// done refuses the first field that no rule took.
func (s source) done() {
	for _, name := range slices.Sorted(maps.Keys(s.values)) {
		s.fail(name, errUnknown)
	}
}

// take returns the value of a field, and nil when there is none.
func (s source) take(name string) any {
	value := s.values[name]
	delete(s.values, name)

	return value
}

// need refuses a request without the field.
func (s source) need(names ...string) {
	for _, name := range names {
		if s.values[name] == nil {
			s.fail(name, errRequired)
		}
	}
}

// keep moves fields with the same name in both versions.
func (s source) keep(target fields, names ...string) {
	for _, name := range names {
		s.rename(target, name, name)
	}
}

// rename moves a field that has another name in OCPP 1.6.
func (s source) rename(target fields, name, name16 string) {
	value := s.take(name)
	if value != nil {
		target[name16] = value
	}
}

// choose moves an enumeration. values gives the value of OCPP 1.6 for each
// value of OCPP 2.1 that it has.
func (s source) choose(
	target fields,
	name, name16 string,
	values map[string]string,
) {
	value := s.take(name)
	if value == nil {
		return
	}

	text := as[string](value)

	value16, known := values[text]
	if !known {
		s.fail(name, fmt.Errorf("%w: %q", errValue, text))
	}

	target[name16] = value16
}

// as returns the value as a T. It is the zero value when the value is another
// type, and then the engine's check of the payload finds the field.
//
//nolint:ireturn // T is a type of the caller, not an interface
func as[T any](value any) T {
	result, ok := value.(T)
	if !ok {
		return *new(T)
	}

	return result
}

// object takes out a field that is an object. given is false when there is
// none.
func (s source) object(name string) (source, bool) {
	values, given := s.take(name).(fields)

	return source{
		path: s.path + name + ".", values: values, state: s.state,
	}, given
}

// list takes out a field that is a list of objects.
func (s source) list(name string) []source {
	items := as[[]any](s.take(name))
	result := make([]source, len(items))

	for index, item := range items {
		values := as[fields](item)
		result[index] = source{
			path:   fmt.Sprintf("%s%s[%d].", s.path, name, index),
			values: values,
			state:  s.state,
		}
	}

	return result
}

// identifier moves the id in an IdTokenType to an IdToken of OCPP 1.6
// (section 7.28), which is a text of 20 characters without a type. The type
// NoAuthorization has no identifier (OCPP 2.1, C02.FR.01), and OCPP 1.6 always
// needs one (section 5.11).
func (s source) identifier(target fields, name, name16 string) {
	const (
		kind            = "type"
		noAuthorization = "NoAuthorization"
	)

	token, given := s.object(name)
	if !given {
		return
	}

	text := as[string](token.take(idToken))
	if utf8.RuneCountInString(text) > maxIdTag {
		token.fail(idToken, errIdTag)
	}

	if token.values[kind] == noAuthorization {
		token.fail(kind, fmt.Errorf("%w: %q", errValue, noAuthorization))
	}

	token.omit(kind)
	token.done()

	target[name16] = text
}

// integer moves a transactionId: a text in OCPP 2.x, and an integer in OCPP
// 1.6 (section 6.35). Only the text of the integer itself will do, so that the
// engine never sends another id than the caller gave.
func (s source) integer(target fields, name string) {
	value := s.take(name)
	if value == nil {
		return
	}

	text := as[string](value)

	number, err := strconv.ParseInt(text, base10, bits32)
	if err != nil || strconv.FormatInt(number, base10) != text {
		s.fail(name, errInteger)
	}

	target[name] = number
}

// evse moves an EVSEType to a connectorId. An OCPP 1.6 station numbers its
// connectors from 1 (section 3.8), and each one charges one EV at a time, as an
// EVSE does. lowest is the lowest id that the message allows.
func (s source) evse(target fields, lowest int64) {
	evse, given := s.object("evse")
	if !given {
		return
	}

	connector := as[json.Number](evse.take("id"))

	number, err := connector.Int64()
	if err == nil && number < lowest {
		evse.fail("id", errEVSE)
	}

	if err == nil && number == wholeStation && evse.values[connectorID] != nil {
		evse.fail(connectorID, errWholeStation)
	}

	evse.onlyConnector()
	evse.done()

	target[connectorID] = connector
}

// onlyConnector takes out the connectorId inside an EVSE.
func (s source) onlyConnector() {
	value := s.take(connectorID)
	if value != nil && value != json.Number(strconv.Itoa(firstEVSE)) {
		s.fail(connectorID, errConnector)
	}
}
