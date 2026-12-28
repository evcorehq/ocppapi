//go:build !functional && !integration

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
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
  "tags": [{"name": "ocppapi.ocpp201.command.v1.CommandService"}],
  "consumes": ["application/json"],
  "produces": ["application/json"],
  "paths": {"/v1/stations/{id}/ocpp201/Reset": {"post": {
    "summary": "Reset resets.",
    "description": "It is quick.",
    "operationId": "CommandService_Reset",
    "parameters": [
      {"name": "id", "in": "path", "required": true, "type": "string"},
      {"name": "body", "in": "body", "required": true, "schema": {
        "$ref":
        "#/definitions/ocppapi.ocpp201.command.v1.CommandService.ResetBody"
      }}
    ],
    "responses": {
      "200": {"description": "A.(streaming responses)", "schema": {
        "title": "Stream result of ocppapi.ocpp201.command.v1.ResetResponse"
      }},
      "default": {"description": "B.", "schema": {}}
    },
    "tags": ["ocppapi.ocpp201.command.v1.CommandService"]
  }}},
  "definitions": {
    "ocppapi.ocpp201.types.v1.Kind": {
      "type": "string",
      "enum": ["KIND_UNSPECIFIED", "KIND_B", "KIND_A"],
      "default": "KIND_UNSPECIFIED"
    },
    "ocppapi.ocpp201.command.v1.CommandService.ResetBody": {
      "type": "object",
      "properties": {
        "type": {"type": "string", "description": "Required. The type."},
        "id": {"type": "string", "title": "Required. The id (dec)"},
        "evse": {"type": "string", "description": "Required for an EVSE."}
      }
    }
  }
}`

// want is the document that source becomes.
const want = `{
  "openapi": "3.1.1",
  "info": {"title": "Test", "version": "v1"},
  "servers": [{
    "url": "https://{host}",
    "description": "Your engine",
    "variables": {"host": {
      "default": "localhost:8080",
      "description": "The host and the port of the API of your engine."
    }}
  }],
  "security": [{"apiToken": []}],
  "tags": [{"name": "OCPP 2.0.1 Command"}],
  "paths": {"/v1/stations/{id}/ocpp201/Reset": {"post": {
    "tags": ["OCPP 2.0.1 Command"],
    "summary": "Reset",
    "description": "Reset resets.\n\nIt is quick.",
    "operationId": "ocpp201_Reset",
    "parameters": [{
      "name": "id", "in": "path", "required": true,
      "schema": {"type": "string"}
    }],
    "requestBody": {"required": true, "content": {"application/json": {
      "schema": {"$ref": "#/components/schemas/ocpp201.command.ResetBody"}
    }}},
    "responses": {
      "200": {
        "description": "A stream of JSON objects, one on each line.",
        "content": {"application/json": {"schema": {
          "title": "Stream result of ocpp201.command.ResetResponse"
        }}}
      },
      "default": {
        "description": "An error: a gRPC status, in JSON.",
        "content": {"application/json": {"schema": {}}}
      }
    }
  }}},
  "components": {
    "schemas": {"ocpp201.types.Kind": {
      "type": "string",
      "enum": ["KIND_B", "KIND_A", "KIND_UNSPECIFIED"]
    }, "ocpp201.command.ResetBody": {
      "type": "object",
      "properties": {
        "type": {"type": "string", "description": "Required. The type."},
        "id": {"type": "string", "title": "Required. The id (dec)"},
        "evse": {"type": "string", "description": "Required for an EVSE."}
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

	const service = "ocppapi.ocpp201.command.v1.CommandService"

	for name, text := range map[string]string{
		"no JSON":       "{",
		"unknown field": strings.Replace(source, `"swagger"`, `"other"`, once),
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

func TestAPI(t *testing.T) {
	t.Parallel()

	const name = "Get"

	for fullName, want := range map[string][]string{
		"ocppapi.admin.v1.OperatorService": {"Operators", name},
		"ocppapi.admin.v1.AdministrationService": {
			"Administration", name,
		},
		"ocppapi.ocpp21.data.v1.DataService": {"OCPP 2.1 Data", "ocpp21_Get"},
	} {
		service, err := newAPI(fullName)
		if err != nil {
			t.Fatal(err)
		}

		got := []string{service.title(), service.operationID(name)}
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", fullName, got, want)
		}
	}
}
