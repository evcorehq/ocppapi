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
}

// schemas returns the schemas of the document, by name.
func schemas(t *testing.T) map[string]schema {
	t.Helper()

	var result struct {
		Components struct {
			Schemas map[string]schema `json:"schemas"`
		} `json:"components"`
	}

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

// descriptors returns the messages and the enumerations of this module, by the
// name of their schema. The schema of a body has the fields of its request.
func descriptors() map[string]protoreflect.Descriptor {
	result := map[string]protoreflect.Descriptor{}

	protoregistry.GlobalFiles.RangeFiles(
		func(file protoreflect.FileDescriptor) bool {
			if !strings.HasPrefix(string(file.Package()), "ocppapi.") {
				return true
			}

			for i := range file.Messages().Len() {
				message := file.Messages().Get(i)
				result[nameOf(message)] = message
			}

			for i := range file.Enums().Len() {
				enum := file.Enums().Get(i)
				result[nameOf(enum)] = enum
			}

			for i := range file.Services().Len() {
				methods := file.Services().Get(i).Methods()
				for j := range methods.Len() {
					input := methods.Get(j).Input()
					name := strings.TrimSuffix(nameOf(input), "Request")
					result[name+"Body"] = input
				}
			}

			return true
		},
	)

	return result
}

// The document describes the JSON that package specjson writes: the types and
// the values are those of the spec.
func TestDocument_schemas(t *testing.T) {
	t.Parallel()

	found := descriptors()

	for name, got := range schemas(t) {
		switch want := found[name].(type) {
		case protoreflect.EnumDescriptor:
			if !slices.Equal(got.Enum, testutil.EnumValues(want)) {
				t.Errorf("%s: values = %q", name, got.Enum)
			}
		case protoreflect.MessageDescriptor:
			for property, schema := range got.Properties {
				field := want.Fields().ByJSONName(property)
				if field == nil {
					t.Errorf("%s.%s is not a field", name, property)

					continue
				}

				checkField(t, schema, field)
			}
		default:
			if !strings.HasPrefix(name, "google.") {
				t.Errorf("%s: no message or enumeration", name)
			}
		}
	}
}

// checkField checks the type of a field, or the schema that it refers to.
func checkField(
	t *testing.T, got schema, field protoreflect.FieldDescriptor,
) {
	t.Helper()

	if field.IsList() {
		if got.Type != "array" || got.Items == nil {
			t.Errorf("%s: schema = %+v", field.FullName(), got)

			return
		}

		got = *got.Items
	}

	kind := testutil.JSONType(field)

	var reference string

	switch {
	case field.Enum() != nil:
		reference = references + nameOf(field.Enum())
	case kind == "object":
		reference = references + nameOf(field.Message())
	default:
	}

	// A reference stands in place of the type.
	if got.Reference != reference || (reference == "" && got.Type != kind) {
		t.Errorf("%s: type %q, reference %q, want %q, %q", field.FullName(),
			got.Type, got.Reference, kind, reference)
	}
}

// No description names a value or a form that the JSON does not have.
func TestDocument_descriptions(t *testing.T) {
	t.Parallel()

	wrong := regexp.MustCompile(`_UNSPECIFIED\b|as JSON\s+text`)

	for name, got := range schemas(t) {
		if wrong.MatchString(got.Description) {
			t.Errorf("%s: description = %q", name, got.Description)
		}

		for property, value := range got.Properties {
			if wrong.MatchString(value.Title + value.Description) {
				t.Errorf("%s.%s: description = %q",
					name, property, value.Title+value.Description)
			}
		}
	}
}
