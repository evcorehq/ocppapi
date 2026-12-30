// Package schemas holds the official JSON schemas of the OCPP messages, and
// checks a request against the one of its message.
//
// The files are the ones of the Open Charge Alliance: OCPP 1.6 with its
// Security Whitepaper, OCPP 2.0.1 (Part 3) and OCPP 2.1 (Part 3).
package schemas

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"path"
	"slices"
	"strings"
)

// The kinds of an [Error].
var (
	// ErrUnknown is a field that the message does not have.
	ErrUnknown = errors.New("no such field")
	// ErrValue is a text that is not a value of the enumeration.
	ErrValue = errors.New("not a value of the enumeration")
	// ErrRequired is a required field that is not there.
	ErrRequired = errors.New("required, and not given")
	// ErrNoSchema tells that the OCPP version does not have the request.
	ErrNoSchema = errors.New("schemas: no such request")
	// ErrPayload is text after the JSON object of the payload.
	ErrPayload = errors.New("schemas: payload: text after the object")
)

//go:embed ocpp16/*.json ocpp201/*Request.json ocpp21/*Request.json
var files embed.FS

// file is where the schema of a request is: its directory, and the end of its
// name after the Action.
type file struct {
	directory string
	suffix    string
}

// fileOf returns where the schemas of a version are.
func fileOf(version string) file {
	switch version {
	case "1.6":
		return file{directory: "ocpp16", suffix: ".json"}
	case "2.0.1":
		return file{directory: "ocpp201", suffix: "Request.json"}
	case "2.1":
		return file{directory: "ocpp21", suffix: "Request.json"}
	default:
		return file{directory: "", suffix: ""}
	}
}

// Error is a field that breaks a schema.
type Error struct {
	// Field is the path of the field, for example "firmware.location" or
	// "getVariableData[0].component".
	Field string
	// Kind is ErrUnknown, ErrValue or ErrRequired.
	Kind error
}

// Error returns the field and what is wrong with it.
func (e *Error) Error() string {
	return e.Field + ": " + e.Kind.Error()
}

// Unwrap returns the kind.
func (e *Error) Unwrap() error {
	return e.Kind
}

// schema is the part of a JSON schema that the check reads.
type schema struct {
	Ref         string            `json:"$ref"`
	Enum        []string          `json:"enum"`
	Required    []string          `json:"required"`
	Properties  map[string]schema `json:"properties"`
	Items       *schema           `json:"items"`
	Definitions map[string]schema `json:"definitions"`
	// Additional is false when the object takes no other property.
	Additional *bool `json:"additionalProperties"`
}

// CheckRequest checks the payload of a request against the schema of its
// OCPP version: "1.6", "2.0.1" or "2.1". It checks the names of the fields,
// the required fields and the enumerations. The OCPP message libraries check
// the other rules, for example lengths and ranges.
//
// The error is [ErrNoSchema], or an [*Error] with the first wrong field.
func CheckRequest(version, action string, payload []byte) error {
	where := fileOf(version)

	text, err := files.ReadFile(
		path.Join(where.directory, action+where.suffix),
	)
	if err != nil {
		return fmt.Errorf("%w: %s of OCPP %s", ErrNoSchema, action, version)
	}

	var root schema

	// Some files start with a byte order mark.
	err = json.Unmarshal([]byte(strings.TrimPrefix(string(text), "\ufeff")),
		&root)
	if err != nil {
		return fmt.Errorf("schemas: %s of OCPP %s: %w", action, version, err)
	}

	var value any

	// A number stays as text, so one that a float64 cannot hold is no error.
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.UseNumber()

	err = decoder.Decode(&value)
	if err != nil {
		return fmt.Errorf("schemas: payload: %w", err)
	}

	_, err = decoder.Token()
	if !errors.Is(err, io.EOF) {
		return ErrPayload
	}

	return checker{definitions: root.Definitions}.value("", root, value)
}

// checker checks values against the schemas of one file.
type checker struct {
	definitions map[string]schema
}

// value checks one value. where is its path.
func (c checker) value(where string, rule schema, value any) error {
	if rule.Ref != "" {
		rule = c.definitions[path.Base(rule.Ref)]
	}

	switch value := value.(type) {
	case map[string]any:
		return c.object(where, rule, value)
	case []any:
		return c.list(where, rule, value)
	case string:
		if rule.Enum != nil && !slices.Contains(rule.Enum, value) {
			return &Error{Field: where, Kind: ErrValue}
		}
	default:
	}

	return nil
}

func (c checker) object(
	where string,
	rule schema,
	object map[string]any,
) error {
	if where != "" {
		where += "."
	}

	for _, name := range slices.Sorted(maps.Keys(object)) {
		err := c.property(where+name, name, rule, object[name])
		if err != nil {
			return err
		}
	}

	for _, name := range rule.Required {
		_, given := object[name]
		if !given {
			return &Error{Field: where + name, Kind: ErrRequired}
		}
	}

	return nil
}

// property checks one field of an object. rule is the schema of the object.
func (c checker) property(
	where, name string,
	rule schema,
	value any,
) error {
	property, known := rule.Properties[name]
	if known {
		return c.value(where, property, value)
	}

	if rule.Additional != nil && !*rule.Additional {
		return &Error{Field: where, Kind: ErrUnknown}
	}

	return nil
}

func (c checker) list(where string, rule schema, items []any) error {
	if rule.Items == nil {
		return nil
	}

	for index, item := range items {
		err := c.value(
			fmt.Sprintf("%s[%d]", where, index), *rule.Items, item,
		)
		if err != nil {
			return err
		}
	}

	return nil
}
