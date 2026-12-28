package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

const (
	// openAPIVersion is the version of OpenAPI that the command writes.
	openAPIVersion = "3.1.1"
	// jsonMedia is the format of every body.
	jsonMedia = "application/json"
	// tokenScheme names the security scheme of the API token.
	tokenScheme = "apiToken"
	// tokenDescription tells how a request carries the API token.
	tokenDescription = "The API token of the operator, " +
		"as `Authorization: Bearer <token>`."
	// definitions and schemas start a reference to a schema, in OpenAPI 2.0
	// and in OpenAPI 3.1.
	definitions = "#/definitions/"
	schemas     = "#/components/schemas/"
	// requiredMark starts the comment of a field that a message must have.
	requiredMark = "Required."
	// unspecified ends the name of the enumeration value for "no value".
	unspecified = "_UNSPECIFIED"
	// streamMark is what the generator adds to the description of a stream.
	streamMark = "(streaming responses)"
	// statusOK is the HTTP status of an answer that is not an error.
	statusOK = "200"
	// inBody is the place of the parameter that is the body.
	inBody = "body"
)

var (
	// errName is the error of two names that become the same one.
	errName = errors.New("two names become the same")
	// errService is the error of a service that has no tag.
	errService = errors.New("the operation has no service of a known API")

	// reference matches a reference to a schema.
	reference = regexp.MustCompile(`"` + definitions + `[^"]+"`)
	// noise matches the parts of a schema name that tell a reader nothing.
	noise = regexp.MustCompile(`^ocppapi\.|\bv1\.|\b\w+Service\.`)
	// ownName matches a full proto name inside the title of a schema.
	ownName = regexp.MustCompile(`ocppapi(\.\w+)+`)
)

// convert returns an OpenAPI 2.0 document as OpenAPI 3.1.
func convert(text []byte) ([]byte, error) {
	text = reference.ReplaceAllFunc(text, func(match []byte) []byte {
		_, name, _ := strings.Cut(string(match), definitions)

		return []byte(`"` + schemas + shortName(name))
	})

	var source swagger

	decoder := json.NewDecoder(bytes.NewReader(text))
	decoder.DisallowUnknownFields()

	err := decoder.Decode(&source)
	if err != nil {
		return nil, fmt.Errorf("decode the document: %w", err)
	}

	result, err := newDocument(source)
	if err != nil {
		return nil, err
	}

	var output bytes.Buffer

	encoder := json.NewEncoder(&output)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")

	err = encoder.Encode(result)
	if err != nil {
		return nil, fmt.Errorf("encode the document: %w", err)
	}

	return output.Bytes(), nil
}

// newDocument returns the OpenAPI 3.1 form of source.
func newDocument(source swagger) (*openAPI, error) {
	models, err := newSchemas(source.Definitions)
	if err != nil {
		return nil, err
	}

	paths, err := newPaths(source.Paths)
	if err != nil {
		return nil, err
	}

	tags := make([]tag, len(source.Tags))

	for index, group := range source.Tags {
		api, err := newAPI(group.Name)
		if err != nil {
			return nil, err
		}

		tags[index] = tag{Name: api.title(), Description: group.Description}
	}

	return &openAPI{
		OpenAPI:  openAPIVersion,
		Info:     source.Info,
		Servers:  []server{engine()},
		Security: []map[string][]string{{tokenScheme: {}}},
		Tags:     tags,
		Paths:    paths,
		Components: components{
			Schemas: models,
			SecuritySchemes: map[string]securityScheme{tokenScheme: {
				Type:        "http",
				Scheme:      "bearer",
				Description: tokenDescription,
			}},
		},
	}, nil
}

// engine returns the address of an engine. Each installation has its own.
func engine() server {
	return server{
		URL:         "https://{host}",
		Description: "Your engine",
		Variables: map[string]serverVariable{"host": {
			Default:     "localhost:8080",
			Description: "The host and the port of the API of your engine.",
		}},
	}
}

// newSchemas returns the schemas under their short names.
func newSchemas(
	source map[string]json.RawMessage,
) (map[string]json.RawMessage, error) {
	result := make(map[string]json.RawMessage, len(source))

	for _, name := range slices.Sorted(maps.Keys(source)) {
		short := shortName(name)
		if _, taken := result[short]; taken {
			return nil, fmt.Errorf("%w: %s", errName, short)
		}

		schema, err := newSchema(source[name])
		if err != nil {
			return nil, fmt.Errorf("schema %s: %w", name, err)
		}

		result[short] = schema
	}

	return result, nil
}

// shortName returns the name of a schema without the parts that all names
// have: "ocppapi.ocpp16.command.v1.CommandService.ResetBody" gives
// "ocpp16.command.ResetBody".
func shortName(name string) string {
	return noise.ReplaceAllString(name, "")
}

// property is the part of a property of a schema that tells whether it is
// required.
type property struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// isRequired reports whether the comment of the property says that it is
// required. The generator writes the first paragraph of a comment without a
// full stop as the title.
func (p property) isRequired() bool {
	return strings.HasPrefix(cmp.Or(p.Title, p.Description), requiredMark)
}

// newSchema returns a schema that lists its required properties, the ones whose
// comment says so. An enumeration has no default value, and the value that
// means "no value" comes last, because a viewer shows the first one as the
// example.
func newSchema(text json.RawMessage) (json.RawMessage, error) {
	var schema struct {
		Enum       []string            `json:"enum"`
		Properties map[string]property `json:"properties"`
	}

	err := json.Unmarshal(text, &schema)
	if err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}

	var fields map[string]any

	err = json.Unmarshal(text, &fields)
	if err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}

	maps.DeleteFunc(schema.Properties, func(_ string, field property) bool {
		return !field.isRequired()
	})

	required := slices.Sorted(maps.Keys(schema.Properties))
	if required != nil {
		fields["required"] = required
	}

	if schema.Enum != nil {
		slices.SortStableFunc(schema.Enum, unspecifiedLast)
		fields["enum"] = schema.Enum
		delete(fields, "default")
	}

	result, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}

	return result, nil
}

// unspecifiedLast compares two values of an enumeration, for a stable sort.
func unspecifiedLast(left, right string) int {
	const before, same, after = -1, 0, 1

	switch isLast := strings.HasSuffix(left, unspecified); {
	case isLast == strings.HasSuffix(right, unspecified):
		return same
	case isLast:
		return after
	default:
		return before
	}
}

// newPaths returns the operations of every path.
func newPaths(
	paths map[string]map[string]swaggerEndpoint,
) (map[string]map[string]endpoint, error) {
	result := make(map[string]map[string]endpoint, len(paths))

	for path, methods := range paths {
		result[path] = make(map[string]endpoint, len(methods))

		for method, source := range methods {
			operation, err := newEndpoint(source)
			if err != nil {
				return nil, fmt.Errorf("%s %s: %w", method, path, err)
			}

			result[path][method] = operation
		}
	}

	return result, nil
}

// newEndpoint returns the OpenAPI 3.1 form of an operation. Its summary is
// the name of the operation, which for a command is its name in the spec.
func newEndpoint(source swaggerEndpoint) (endpoint, error) {
	// The generator gives an operation one tag: its service.
	api, err := newAPI(strings.Join(source.Tags, " "))
	if err != nil {
		return endpoint{}, err
	}

	_, name, _ := strings.Cut(source.OperationID, "_")

	result := endpoint{
		Tags:    []string{api.title()},
		Summary: name,
		Description: strings.TrimSpace(
			source.Summary + "\n\n" + source.Description,
		),
		OperationID: api.operationID(name),
		Parameters:  nil,
		RequestBody: nil,
		Responses:   make(map[string]response, len(source.Responses)),
	}

	for _, value := range source.Parameters {
		if value.In == inBody {
			result.RequestBody = &body{
				Required: value.Required, Content: content(value.Schema),
			}

			continue
		}

		result.Parameters = append(result.Parameters, parameter{
			Name:        value.Name,
			In:          value.In,
			Description: value.Description,
			Required:    value.Required,
			Schema:      valueSchema{Type: value.Type, Format: value.Format},
		})
	}

	for status, answer := range source.Responses {
		result.Responses[status] = newResponse(status, answer)
	}

	return result, nil
}

// newResponse returns the OpenAPI 3.1 form of a response.
func newResponse(status string, source swaggerResponse) response {
	description := "The answer."

	switch {
	case status != statusOK:
		description = "An error: a gRPC status, in JSON."
	case strings.HasSuffix(source.Description, streamMark):
		description = "A stream of JSON objects, one on each line."
	default:
	}

	schema := ownName.ReplaceAllFunc(source.Schema, func(name []byte) []byte {
		return []byte(shortName(string(name)))
	})

	return response{Description: description, Content: content(schema)}
}

// content returns a body in JSON.
func content(schema json.RawMessage) map[string]media {
	return map[string]media{jsonMedia: {Schema: schema}}
}
