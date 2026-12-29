//go:build !functional && !integration

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

// once is the number of replacements in a document.
const once = 1

// source is a document of protoc-gen-openapiv2 with one operation. The tests
// replace parts of it.
const source = `{
  "swagger": "2.0",
  "info": {"title": "Test", "version": "v1"},
  "tags": [{"name": "ocppapi.command.v1.CommandService"}],
  "consumes": ["application/json"],
  "produces": ["application/json"],
  "paths": {"/v1/stations/{id}/commands/Reset": {"post": {
    "summary": "Reset resets.",
    "description": "- A: one\n    line.\n  - B: two.",
    "operationId": "CommandService_Reset",
    "parameters": [
      {"name": "id", "in": "path", "required": true, "type": "string"},
      {"name": "body", "in": "body", "required": true, "schema": {
        "$ref":
        "#/definitions/ocppapi.command.v1.CommandService.ResetBody"
      }}
    ],
    "responses": {
      "200": {"description": "A.(streaming responses)", "schema": {
        "title": "Stream result of ocppapi.command.v1.ResetResponse"
      }},
      "default": {"description": "B.", "schema": {"type": "object"}}
    },
    "tags": ["ocppapi.command.v1.CommandService"]
  }}},
  "definitions": {
    "ocppapi.ocpp16.types.v1.ValueFormat": {
      "type": "string",
      "enum": ["VALUE_FORMAT_UNSPECIFIED", "VALUE_FORMAT_RAW"],
      "default": "VALUE_FORMAT_UNSPECIFIED",
"description": "A.\n\n - VALUE_FORMAT_UNSPECIFIED: No.\n - VALUE_FORMAT_RAW: R."
    },
    "ocppapi.ocpp21.types.v1.ControlModeEnumType": {
      "type": "string",
      "title": "The mode (2.1)",
"description": "- CONTROL_MODE_ENUM_TYPE_UNSPECIFIED: No.` +
	`\n - CONTROL_MODE_ENUM_TYPE_SCHEDULED_CONTROL: S.\n - x"
    },
    "ocppapi.ocpp21.types.v1.ChargingSchedulePeriodType": {
      "type": "object",
      "title": "A period",
      "properties": {"limit": {"type": "string"}}
    },
    "ocppapi.command.v1.CommandService.ResetBody": {
      "type": "object",
      "properties": {
        "type": {"type": "string", "description": "Required. The type."},
        "id": {"type": "string", "title": "Required. The id (dec)"},
        "evse": {"type": "string", "description": "Required for an EVSE."},
        "customData": {"type": "string", "description": "A, as JSON\ntext."}
      }
    }
  }
}`

// want is the document that source becomes.
const want = `{
  "openapi": "3.1.1",
  "info": {"title": "Test", "version": "v1"},
  "servers": [{
    "url": "{scheme}://{host}",
    "description": "Your engine",
    "variables": {
      "scheme": {
        "enum": ["http", "https"],
        "default": "http",
        "description": "Use https if your engine has a TLS certificate."
      },
      "host": {
        "default": "localhost:8080",
        "description": "The host and the port of the API of your engine."
      }
    }
  }],
  "security": [{"apiToken": []}],
  "tags": [{"name": "Command"}],
  "paths": {"/v1/stations/{id}/commands/Reset": {"post": {
    "tags": ["Command"],
    "summary": "Reset",
    "description": "Reset resets.\n\n  - A: one\n    line.\n  - B: two.",
    "operationId": "Reset",
    "parameters": [{
      "name": "id", "in": "path", "required": true,
      "schema": {"type": "string"}
    }],
    "requestBody": {"required": true, "content": {"application/json": {
      "schema": {"$ref": "#/components/schemas/command.ResetBody"}
    }}},
    "responses": {
      "200": {
        "description": "A stream of JSON objects, one on each line.",
        "content": {"application/json": {"schema": {
          "title": "Stream result of command.ResetResponse"
        }}}
      },
      "default": {
        "description": "An error: a gRPC status, or an object with it.",
        "content": {"application/json": {"schema": {"anyOf": [
          {"type": "object"},
          {
            "type": "object", "properties": {"error": {"type": "object"}},
            "required": ["error"]
          }
        ]}}}
      }
    }
  }}},
  "components": {
    "schemas": {"ocpp16.types.ValueFormat": {
      "type": "string",
      "enum": ["Raw", "SignedData"],
"description": "A.\n\n - Raw: R."
    }, "ocpp21.types.ControlModeEnumType": {
      "type": "string",
      "enum": ["ScheduledControl", "DynamicControl"],
      "description": "The mode (2.1)\n\n - ScheduledControl: S.\n - x"
    }, "ocpp21.types.ChargingSchedulePeriodType": {
      "type": "object",
      "description": "A period",
      "properties": {"limit": {"type": "number"}}
    }, "command.ResetBody": {
      "type": "object",
      "properties": {
        "type": {"type": "string", "description": "Required. The type."},
        "id": {"type": "string", "description": "Required. The id (dec)"},
        "evse": {"type": "string", "description": "Required for an EVSE."},
        "customData": {"description": "A."}
      },
      "required": ["id", "type"]
    }},
    "securitySchemes": {"apiToken": {
      "type": "http",
      "scheme": "bearer",
      "description": "DESCRIPTION"
    }}
  }
}`

// decode returns a JSON text as a value.
func decode(t *testing.T, text []byte) any {
	t.Helper()

	var result any

	err := json.Unmarshal(text, &result)
	if err != nil {
		t.Fatal(err)
	}

	return result
}

func TestRun(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer

	err := run(strings.NewReader(source), &output)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(
		decode(t, output.Bytes()), decode(t, []byte(strings.Replace(
			want, "DESCRIPTION", tokenDescription, once,
		))),
	) {
		t.Errorf("got %s", output.String())
	}
}

func TestRun_readError(t *testing.T) {
	t.Parallel()

	err := run(iotest.ErrReader(errName), new(bytes.Buffer))
	if !errors.Is(err, errName) {
		t.Errorf("error = %v", err)
	}
}

// A document that the command does not fully understand is an error, so
// nothing gets lost.
func TestConvert_refuses(t *testing.T) {
	t.Parallel()

	const service = "ocppapi.command.v1.CommandService"

	for name, text := range map[string]string{
		"no JSON":       "{",
		"unknown field": strings.Replace(source, `"swagger"`, `"other"`, once),
		"schema without a proto": strings.Replace(
			source, "ValueFormat", "Unknown", once,
		),
		"schema": strings.Replace(
			source, `"properties": {`, `"properties": 1, "x": {`, once,
		),
		"service of a tag": strings.Replace(source, service, "Other", once),
		"service of an operation": strings.Replace(
			source, `"tags": ["`+service, `"tags": ["Other`, once,
		),
	} {
		_, err := convert([]byte(text))
		if err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestNewSchemas_sameName(t *testing.T) {
	t.Parallel()

	_, err := newSchemas(map[string]json.RawMessage{
		"ocppapi.admin.v1.Station": json.RawMessage("{}"),
		"admin.Station":            json.RawMessage("{}"),
	})
	if !errors.Is(err, errName) {
		t.Errorf("error = %v", err)
	}
}

// An enumeration keeps the text of its comment, with no empty item in place of
// the list of values.
func TestNewSchema_noValueList(t *testing.T) {
	t.Parallel()

	const name = "ocppapi.ocpp16.types.v1.ValueFormat"

	for text, want := range map[string]any{
		`{"type":"string"}`:                       nil,
		`{"type":"string","description":"Text."}`: "Text.",
	} {
		made, err := newSchema(name, json.RawMessage(text))
		if err != nil {
			t.Fatal(err)
		}

		var schema map[string]any

		err = json.Unmarshal(made, &schema)
		if err != nil {
			t.Fatal(err)
		}

		if got := schema["description"]; got != want {
			t.Errorf("%s: description %v, want %v", text, got, want)
		}
	}
}

func TestTitleOf(t *testing.T) {
	t.Parallel()

	for name, want := range map[string]string{
		"ocppapi.admin.v1.OperatorService":       "Operators",
		"ocppapi.admin.v1.AdministrationService": "Administration",
		"ocppapi.data.v1.DataService":            "Data",
	} {
		got, err := titleOf(name)
		if err != nil || got != want {
			t.Errorf("%s: got %q, %v, want %q", name, got, err, want)
		}
	}
}
