//go:build !functional && !integration

package openapi_test

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"testing"

	// The protos that the document describes.
	_ "github.com/evcorehq/ocppapi/admin"
	_ "github.com/evcorehq/ocppapi/data"
	_ "github.com/evcorehq/ocppapi/events"
	"github.com/evcorehq/ocppapi/internal/testutil"
	"github.com/evcorehq/ocppapi/openapi"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

// references starts a reference to a schema of the document.
const references = "#/components/schemas/"

// schema is the part of a schema that the tests read.
type schema struct {
	Reference   string            `json:"$ref"`
	Type        string            `json:"type"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Enum        []string          `json:"enum"`
	Properties  map[string]schema `json:"properties"`
	Items       *schema           `json:"items"`
	MinItems    int               `json:"minItems"`
}

// components is the part of the document with the schemas.
type components struct {
	Schemas map[string]schema `json:"schemas"`
}

// content is the part of the document that the tests read.
type content struct {
	Components components `json:"components"`
}

// schemas returns the schemas of the document, by name.
func schemas(t *testing.T) map[string]schema {
	t.Helper()

	var result content

	err := json.Unmarshal(openapi.Document(), &result)
	if err != nil {
		t.Fatal(err)
	}

	return result.Components.Schemas
}

// nameOf returns the name that the document gives a message or an enumeration.
func nameOf(found protoreflect.Descriptor) string {
	name := strings.TrimPrefix(string(found.FullName()), "ocppapi.")

	return strings.Replace(name, "v1.", "", len("1"))
}

// names holds the messages and the enumerations of this module, by the name of
// their schema.
type names map[string]protoreflect.Descriptor

// descriptors returns the messages and the enumerations of this module.
func descriptors() names {
	result := names{}

	protoregistry.GlobalFiles.RangeFiles(
		func(file protoreflect.FileDescriptor) bool {
			if strings.HasPrefix(file.Path(), "ocppapi/") {
				addTypes(result, file)
				addBodies(result, file)
			}

			return true
		},
	)

	return result
}

func addTypes(result names, file protoreflect.FileDescriptor) {
	for i := range file.Messages().Len() {
		message := file.Messages().Get(i)
		result[nameOf(message)] = message
	}

	for i := range file.Enums().Len() {
		enum := file.Enums().Get(i)
		result[nameOf(enum)] = enum
	}
}

// addBodies adds the body of each request, which has the fields of the request.
func addBodies(result names, file protoreflect.FileDescriptor) {
	for i := range file.Services().Len() {
		methods := file.Services().Get(i).Methods()
		for j := range methods.Len() {
			input := methods.Get(j).Input()
			name := strings.TrimSuffix(nameOf(input), "Request")
			result[name+"Body"] = input
		}
	}
}

// The document describes the JSON that package specjson writes: the types and
// the values are those of the spec.
func TestDocument_schemas(t *testing.T) {
	t.Parallel()

	found := descriptors()

	for name, got := range schemas(t) {
		if !strings.HasPrefix(name, "google.") {
			checkSchema(t, name, got, found[name])
		}
	}
}

// checkSchema compares a schema with its message or its enumeration.
func checkSchema(
	t *testing.T, name string, got schema, want protoreflect.Descriptor,
) {
	t.Helper()

	switch want := want.(type) {
	case protoreflect.EnumDescriptor:
		if !slices.Equal(got.Enum, testutil.EnumValues(want)) {
			t.Errorf("%s: values = %q", name, got.Enum)
		}
	case protoreflect.MessageDescriptor:
		checkFields(t, got, want)
	default:
		t.Errorf("%s: no message or enumeration", name)
	}
}

// checkFields checks that each property of a schema is a field of the message.
func checkFields(
	t *testing.T, got schema, message protoreflect.MessageDescriptor,
) {
	t.Helper()

	for property, value := range got.Properties {
		field := message.Fields().ByJSONName(property)
		if field == nil {
			t.Errorf("%s.%s is not a field", message.FullName(), property)

			continue
		}

		checkField(t, value, field)
	}
}

// checkField checks the type of a field, or the schema that it refers to.
func checkField(
	t *testing.T, got schema, field protoreflect.FieldDescriptor,
) {
	t.Helper()

	if field.IsList() {
		if got.Type != "array" || got.Items == nil ||
			got.MinItems != testutil.MinItems(field) {
			t.Fatalf("%s: schema = %+v", field.FullName(), got)
		}

		got = *got.Items
	}

	kind := testutil.JSONType(field)
	reference := referenceOf(field)

	// A reference stands in place of the type.
	if got.Reference != reference || (reference == "" && got.Type != kind) {
		t.Errorf("%s: type %q, reference %q, want %q, %q", field.FullName(),
			got.Type, got.Reference, kind, reference)
	}
}

// referenceOf returns the reference to the schema of a message or of an
// enumeration. It is empty for another field.
func referenceOf(field protoreflect.FieldDescriptor) string {
	switch {
	case field.Enum() != nil:
		return references + nameOf(field.Enum())
	case testutil.JSONType(field) == "object":
		return references + nameOf(field.Message())
	default:
		return ""
	}
}

// A model has its own name in the document. A title would replace it, and the
// generator makes one from a comment without a full stop at its end.
func TestDocument_noTitles(t *testing.T) {
	t.Parallel()

	for name, got := range schemas(t) {
		if titles := titlesOf(got); titles != "" {
			t.Errorf("%s: titles %q", name, titles)
		}
	}
}

// titlesOf returns the titles of a schema and of its properties, as one text.
func titlesOf(source schema) string {
	var result strings.Builder

	result.WriteString(source.Title)

	for _, property := range source.Properties {
		result.WriteString(property.Title)
	}

	return result.String()
}

// OCPP 2.x requires these fields, but a station of OCPP 1.6 may leave them out.
// So the document says when they are not there.
func TestDocument_requiredIn2(t *testing.T) {
	t.Parallel()

	all := schemas(t)

	for name, fields := range map[string][]string{
		"command.CompositeScheduleType": {
			"evseId", "duration", "scheduleStart",
		},
		"command.UpdateFirmwareResponse": {"status"},
	} {
		for _, field := range fields {
			got := strings.Join(strings.Fields(
				all[name].Properties[field].Description,
			), " ")
			if !strings.HasPrefix(got, "Required in OCPP 2.x.") ||
				!strings.Contains(got, "Not set when an OCPP 1.6 station") {
				t.Errorf("%s.%s: %q", name, field, got)
			}
		}
	}
}

// The document describes the detail of an ABORTED command, with the texts of
// its proto.
func TestDocument_callError(t *testing.T) {
	t.Parallel()

	const fields = 3

	got := schemas(t)["command.CallError"]
	if got.Description == "" || len(got.Properties) != fields {
		t.Errorf("got %+v", got)
	}

	for name, property := range got.Properties {
		if property.Description == "" {
			t.Errorf("%s: no description", name)
		}
	}
}

// No description names a value or a form that the JSON does not have.
func TestDocument_descriptions(t *testing.T) {
	t.Parallel()

	const none = 0

	wrong := regexp.MustCompile(
		`UNSPECIFIED\b|as JSON\s+text|decimal\s+text`,
	)

	for name, got := range schemas(t) {
		texts := make([]string, none, len(got.Properties))
		for _, value := range got.Properties {
			texts = append(texts, value.Description)
		}

		if slices.ContainsFunc(
			append(texts, got.Description), wrong.MatchString,
		) {
			t.Errorf("%s: descriptions = %q", name, texts)
		}
	}
}
