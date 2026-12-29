// Package testutil compares the protos with the official JSON schemas of the
// OCPP messages, for the contract tests of the API packages.
package testutil

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/evcorehq/ocppapi/internal/specoption"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// definitions is the prefix of a reference in a JSON schema.
const definitions = "#/definitions/"

// timestamp is the message of a dateTime.
const timestamp protoreflect.FullName = "google.protobuf.Timestamp"

// schema is the part of a JSON schema of the spec (Part 3) that the tests
// read.
type schema struct {
	Ref         string            `json:"$ref"`
	Type        string            `json:"type"`
	Format      string            `json:"format"`
	Enum        []string          `json:"enum"`
	Required    []string          `json:"required"`
	Properties  map[string]schema `json:"properties"`
	Items       *schema           `json:"items"`
	MaxLength   *int              `json:"maxLength"`
	MaxItems    *int              `json:"maxItems"`
	Definitions map[string]schema `json:"definitions"`
}

// checker compares proto messages with the schema of one OCPP message.
type checker struct {
	definitions map[string]schema
	// more holds the values that the API adds to an enumeration, by its name.
	more map[string][]string
	// checked holds the datatypes compared so far, because some of them
	// appear more than once.
	checked map[protoreflect.FullName]bool
	// comments holds the comments of the protos read so far, by their path.
	comments map[string]comments
}

// message compares a proto message with its schema: the same fields, with the
// JSON names of the spec. Only one of the two has a field of skip.
func (c checker) message(
	t *testing.T,
	got protoreflect.MessageDescriptor,
	want schema,
	skip ...string,
) {
	t.Helper()

	if c.checked[got.FullName()] {
		return
	}

	c.checked[got.FullName()] = true

	fields := got.Fields()
	differ := slices.Collect(maps.Keys(want.Properties))

	for index := range fields.Len() {
		field := fields.Get(index)

		property, found := want.Properties[field.JSONName()]
		if !found {
			differ = append(differ, field.JSONName())

			continue
		}

		differ = slices.DeleteFunc(differ, func(name string) bool {
			return name == field.JSONName()
		})
		comment := c.commentOf(t, field)

		checkPresence(t, field, want, comment)
		checkComment(t, field, want, comment)
		c.field(t, field, property)
	}

	slices.Sort(differ)

	if !slices.Equal(differ, slices.Sorted(slices.Values(skip))) {
		t.Errorf("%s: only the API or only the spec has %v, want %v",
			got.FullName(), differ, skip)
	}
}

// commentOf returns the comment of a field in its proto.
func (c checker) commentOf(
	t *testing.T, field protoreflect.FieldDescriptor,
) string {
	t.Helper()

	path := field.ParentFile().Path()
	if c.comments[path] == nil {
		c.comments[path] = commentsOf(t, field.ParentFile())
	}

	return c.comments[path][field.FullName()]
}

// field compares one field with its property.
func (c checker) field(
	t *testing.T,
	got protoreflect.FieldDescriptor,
	want schema,
) {
	t.Helper()

	if want.Items != nil {
		want = *want.Items
	}

	// The schemas of OCPP 1.6 write a datatype inside its field, with no name.
	name, isReference := strings.CutPrefix(want.Ref, definitions)
	if isReference && name != "CustomDataType" {
		want = c.definitions[name]
	}

	switch {
	case want.Enum != nil:
		c.enum(t, got, name, want.Enum)
	case want.Properties != nil:
		c.class(t, got, name, want)
	default:
		checkScalar(t, got, want, name)
	}
}

// class checks a field that holds a class. name is empty when the schema has
// none.
func (c checker) class(
	t *testing.T, got protoreflect.FieldDescriptor, name string, want schema,
) {
	t.Helper()

	if got.Message() == nil ||
		(name != "" && string(got.Message().Name()) != name) {
		t.Errorf("%s is not a %s", got.FullName(), name)

		return
	}

	c.message(t, got.Message(), want)
}

// checkPresence checks that a list of the class is a list in the API, and
// that a field is optional in the API when it is in the class.
func checkPresence(
	t *testing.T, got protoreflect.FieldDescriptor, class schema,
	comment string,
) {
	t.Helper()

	name := got.JSONName()

	if got.IsList() != (class.Properties[name].Type == "array") {
		t.Errorf("%s: list = %t", got.FullName(), got.IsList())
	}

	required := slices.Contains(class.Required, name)

	if losesOptional(got) && !required &&
		!strings.HasPrefix(comment, requiredHere) {
		t.Errorf("%s is optional in the spec", got.FullName())
	}

	if got.HasOptionalKeyword() && required &&
		!strings.HasPrefix(comment, onlyIn2) {
		t.Errorf("%s is required in the spec", got.FullName())
	}
}

// losesOptional reports whether the API cannot tell that the field was not
// sent. An enumeration has UNSPECIFIED for that, and a list is empty.
func losesOptional(field protoreflect.FieldDescriptor) bool {
	return !field.IsList() && field.Kind() != protoreflect.EnumKind &&
		!field.HasPresence()
}

// checkValueNames checks that the name of each value in the proto is its spec
// value, so that no two are swapped.
func checkValueNames(t *testing.T, enum protoreflect.EnumDescriptor) {
	t.Helper()

	for index := range enum.Values().Len() {
		value := enum.Values().Get(index)

		text, found := specoption.Value(value)
		if !found {
			continue
		}

		if letters(string(value.Name())) !=
			letters(string(enum.Name())+text) {
			t.Errorf("%s has the spec value %q", value.FullName(), text)
		}
	}
}

// letters returns the letters and the digits of a name in upper case. The names
// of the protos and of the spec separate their words in different ways.
func letters(name string) string {
	const none = -1

	return strings.Map(func(char rune) rune {
		if unicode.IsLetter(char) || unicode.IsDigit(char) {
			return unicode.ToUpper(char)
		}

		return none
	}, name)
}

// enum checks that an enumeration holds UNSPECIFIED and then the spec values.
func (c checker) enum(
	t *testing.T, field protoreflect.FieldDescriptor, name string,
	want []string,
) {
	t.Helper()

	enum := field.Enum()
	if enum == nil || (name != "" && string(enum.Name()) != name) {
		t.Errorf("%s is not a %s", field.FullName(), name)

		return
	}

	checkValueNames(t, enum)

	got := specValues(t, enum)
	want = slices.Concat(want, c.more[string(enum.Name())])

	// Some schemas list the same values in another order. Those of OCPP 1.6
	// have Celsius with a spelling mistake too, or only that (errata v1.0, item
	// 2.1).
	for index, value := range want {
		//nolint:misspell // the schemas have the mistake.
		want[index] = strings.ReplaceAll(value, "Celcius", "Celsius")
	}

	slices.Sort(got)
	slices.Sort(want)
	want = slices.Compact(want)

	if !slices.Equal(got, want) {
		t.Errorf("%s = %q, want %q", enum.FullName(), got, want)
	}
}

// kindOf returns the kind of the field for a scalar of a schema.
func kindOf(want schema) protoreflect.Kind {
	switch {
	case want.Type == "integer":
		return protoreflect.Int32Kind
	case want.Type == "boolean":
		return protoreflect.BoolKind
	case want.Format == "date-time":
		return protoreflect.MessageKind
	default:
		return protoreflect.StringKind
	}
}

// checkScalar checks the kind and the encoding of a field that holds no class
// and no enumeration. name is CustomDataType or empty.
func checkScalar(
	t *testing.T, got protoreflect.FieldDescriptor, want schema, name string,
) {
	t.Helper()

	anyJSON := name != "" || want.Type == ""
	if specoption.IsJSON(got) != anyJSON {
		t.Errorf("%s: holds JSON = %t", got.FullName(), !anyJSON)
	}

	decimal := want.Type == "number"
	if specoption.IsDecimal(got) != decimal {
		t.Errorf("%s: is a decimal = %t", got.FullName(), !decimal)
	}

	kind := kindOf(want)
	if got.Kind() != kind {
		t.Errorf("%s is a %s, want a %s", got.FullName(), got.Kind(), kind)
	}

	if got.Message() != nil && got.Message().FullName() != timestamp {
		t.Errorf("%s is no %s", got.FullName(), timestamp)
	}
}

// specValues returns the spec value of each value of the enumeration, without
// UNSPECIFIED. Every other value must have one.
func specValues(t *testing.T, enum protoreflect.EnumDescriptor) []string {
	t.Helper()

	const unspecified = 0

	var values []string

	for index := range enum.Values().Len() {
		value := enum.Values().Get(index)

		text, found := specoption.Value(value)
		if found == (value.Number() == unspecified) {
			t.Errorf("%s: has a spec value = %t", value.FullName(), found)
		}

		if found {
			values = append(values, text)
		}
	}

	return values
}

// CheckMessage compares a message with the schema in the file: the same
// fields, with the JSON names of the spec, and what their comments say of them.
// more holds the values that the API adds to an enumeration, by its name. skip
// are the fields that only the API has, or only the spec.
func CheckMessage(
	t *testing.T,
	file string,
	message protoreflect.MessageDescriptor,
	more map[string][]string,
	skip ...string,
) {
	t.Helper()

	//nolint:gosec // the test names the file
	text, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}

	var want schema

	err = json.Unmarshal(text, &want)
	if err != nil {
		t.Fatal(err)
	}

	checker{
		definitions: want.Definitions,
		more:        more,
		checked:     map[protoreflect.FullName]bool{},
		comments:    map[string]comments{},
	}.message(t, message, want, skip...)
}
