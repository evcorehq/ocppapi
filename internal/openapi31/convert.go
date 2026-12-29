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
	// plainScheme is the URL scheme of an engine without a TLS certificate.
	plainScheme = "http"
	// tokenDescription tells how a request carries the API token.
	tokenDescription = "The API token of the operator, " +
		"as `Authorization: Bearer <token>`."
	// definitions and schemas start a reference to a schema, in OpenAPI 2.0
	// and in OpenAPI 3.1.
	definitions = "#/definitions/"
	schemas     = "#/components/schemas/"
	// requiredMark starts the comment of a field that a message must have.
	requiredMark = "Required."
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
		title, err := titleOf(group.Name)
		if err != nil {
			return nil, err
		}

		tags[index] = tag{Name: title, Description: group.Description}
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

// engine returns the address of an engine. Each installation has its own. The
// default is that of a new installation, which has no TLS certificate yet.
func engine() server {
	return server{
		URL:         "{scheme}://{host}",
		Description: "Your engine",
		Variables: map[string]serverVariable{
			"scheme": {
				Enum:        []string{plainScheme, "https"},
				Default:     plainScheme,
				Description: "Use https if your engine has a TLS certificate.",
			},
			"host": {
				Enum:        nil,
				Default:     "localhost:8080",
				Description: "The host and the port of the API of your engine.",
			},
		},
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

		schema, err := newSchema(name, source[name])
		if err != nil {
			return nil, fmt.Errorf("schema %s: %w", name, err)
		}

		result[short] = schema
	}

	// The errors of a command need it.
	if _, hasErrors := result[status]; hasErrors {
		result[callError] = json.RawMessage(callErrorSchema)
	}

	return result, nil
}

// shortName returns the name of a schema without the parts that all names
// have: "ocppapi.command.v1.CommandService.ResetBody" gives
// "command.ResetBody".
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

// newSchema returns the schema with the proto name. It lists its required
// properties, the ones whose comment says so, and has the JSON form of package
// specjson.
func newSchema(name string, text json.RawMessage) (json.RawMessage, error) {
	var schema struct {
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

	err = writeAsSpec(name, fields)
	if err != nil {
		return nil, err
	}

	moveTitles(fields)

	result, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}

	return result, nil
}

// moveTitles puts the title of a schema, and those of its properties, at the
// start of the description. The generator makes a title from a first paragraph
// that has no full stop at its end. A reader would see it as the name.
func moveTitles(schema map[string]any) {
	moveTitle(schema)

	properties, hasProperties := schema["properties"].(map[string]any)
	if !hasProperties {
		return
	}

	for _, property := range properties {
		field, isSchema := property.(map[string]any)
		if isSchema {
			moveTitle(field)
		}
	}
}

// moveTitle puts the title of one schema at the start of its description.
func moveTitle(schema map[string]any) {
	const (
		title     = "title"
		paragraph = "\n\n"
	)

	text, hasTitle := schema[title].(string)
	if !hasTitle {
		return
	}

	rest, hasRest := schema[description].(string)
	if hasRest && strings.HasPrefix(rest, "- ") {
		rest = " " + rest
	}

	schema[description] = strings.TrimSuffix(text+paragraph+rest, paragraph)
	delete(schema, title)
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
	title, err := titleOf(strings.Join(source.Tags, " "))
	if err != nil {
		return endpoint{}, err
	}

	_, name, _ := strings.Cut(source.OperationID, "_")

	result := endpoint{
		Tags:    []string{title},
		Summary: name,
		Description: strings.TrimSpace(
			source.Summary + "\n\n" + aligned(source.Description),
		),
		OperationID: name,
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

	for code, answer := range source.Responses {
		if code != statusOK {
			result.Responses[code] = errorResponse(source, answer.Schema)

			continue
		}

		result.Responses[code] = newResponse(answer)
	}

	return result, nil
}

// aligned returns the description with its first list item on the level of the
// others. The generator removes the space at the start of the text.
func aligned(description string) string {
	const (
		item   = "- "
		indent = "  "
	)

	if strings.HasPrefix(description, item) &&
		strings.Contains(description, "\n"+indent+item) {
		return indent + description
	}

	return description
}

// newResponse returns the OpenAPI 3.1 form of an answer that is not an error.
func newResponse(source swaggerResponse) response {
	description := "The answer."
	if strings.HasSuffix(source.Description, streamMark) {
		description = "A stream of JSON objects, one on each line."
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
