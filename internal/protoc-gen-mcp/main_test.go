//go:build !functional && !integration

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/evcorehq/ocppapi/internal/plugin"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/pluginpb"
)

// testFile is the proto file of the run.
const testFile = "example.proto"

// fieldTypeString is the type of a string field.
const fieldTypeString = "TYPE_STRING"

// run is a run of the plugin for a service with a unary RPC and a stream. The
// verbs are the type of the only field of the request and its comment.
const run = `
file_to_generate: "example.proto"
proto_file {
  name: "example.proto"
  package: "ocppapi.ocpp21.data.v1"
  syntax: "proto3"
  dependency: "google/protobuf/timestamp.proto"
  options { go_package: "example.com/data;data" }
  message_type {
    name: "Request"
    field {
      name: "station_id" json_name: "stationId" number: 1
      label: LABEL_OPTIONAL type: %s
    }
  }
  message_type {
    name: "Values"
    field {
      name: "kind" json_name: "kind" number: 1
      label: LABEL_OPTIONAL type: TYPE_ENUM
      type_name: ".ocppapi.ocpp21.data.v1.Kind"
    }
    field {
      name: "count" json_name: "count" number: 2
      label: LABEL_OPTIONAL type: TYPE_INT32
    }
    field {
      name: "is_open" json_name: "isOpen" number: 3
      label: LABEL_OPTIONAL type: TYPE_BOOL
    }
    field {
      name: "at" json_name: "at" number: 4
      label: LABEL_OPTIONAL type: TYPE_MESSAGE
      type_name: ".google.protobuf.Timestamp"
    }
    field {
      name: "parts" json_name: "parts" number: 5
      label: LABEL_REPEATED type: TYPE_MESSAGE
      type_name: ".ocppapi.ocpp21.data.v1.Empty"
    }
  }
  message_type { name: "Empty" }
  enum_type {
    name: "Kind"
    value { name: "KIND_UNSPECIFIED" number: 0 }
    value { name: "KIND_A" number: 1 }
  }
  service {
    name: "DataService"
    method {
      name: "GetStation"
      input_type: ".ocppapi.ocpp21.data.v1.Request"
      output_type: ".ocppapi.ocpp21.data.v1.Request"
    }
    method {
      name: "Subscribe" server_streaming: true
      input_type: ".ocppapi.ocpp21.data.v1.Request"
      output_type: ".ocppapi.ocpp21.data.v1.Request"
    }
  }
  source_code_info {
    location { path: [4, 0, 2, 0] span: [0, 0, 0] leading_comments: %q }
  }
}`

// newRun returns the run with a field of the type with the comment.
func newRun(t *testing.T, fieldType, comment string) *protogen.Plugin {
	t.Helper()

	return pluginOf(t, fmt.Appendf(nil, run, fieldType, comment))
}

// pluginOf returns the run in text, a CodeGeneratorRequest.
func pluginOf(t *testing.T, text []byte) *protogen.Plugin {
	t.Helper()

	request := new(pluginpb.CodeGeneratorRequest)

	err := prototext.Unmarshal(text, request)
	if err != nil {
		t.Fatal(err)
	}

	request.ProtoFile = append(
		[]*descriptorpb.FileDescriptorProto{
			protodesc.ToFileDescriptorProto(
				timestamppb.File_google_protobuf_timestamp_proto,
			),
		},
		request.GetProtoFile()...,
	)

	var options protogen.Options

	result, err := options.New(request)
	if err != nil {
		t.Fatal(err)
	}

	return result
}

// A unary RPC is a tool. A stream is not, because a tool call has one answer.
func TestGenerate(t *testing.T) {
	t.Parallel()

	result := newRun(t, fieldTypeString,
		" Required. The station\n identity.\n\n Second paragraph.\n")

	err := generate(result)
	if err != nil {
		t.Fatal(err)
	}

	const want = `[
  {
    "name": "GetStation",
    "description": "",
    "inputSchema": {
      "type": "object",
      "properties": {
        "stationId": {
          "type": "string",
          "description": "Required. The station identity.\n\nSecond paragraph."
        }
      },
      "required": [
        "stationId"
      ],
      "additionalProperties": false
    },
    "readOnly": true,
    "method": "/ocppapi.ocpp21.data.v1.DataService/GetStation"
  }
]
`

	const one = 1

	files := result.Response().GetFile()
	if len(files) != one {
		t.Fatalf("%d files, want one", len(files))
	}

	for _, file := range files {
		if file.GetName() != outputFile || file.GetContent() != want {
			t.Errorf("%s = %s, want %s",
				file.GetName(), file.GetContent(), want)
		}
	}
}

// A command reaches the station, so no tool of the Command API is read-only,
// also when its name starts with Get.
func TestReadOnly_command(t *testing.T) {
	t.Parallel()

	for api, want := range map[string]bool{
		"ocpp21.data": true, "command": false,
	} {
		text := strings.ReplaceAll(run, "ocpp21.data", api)
		result := pluginOf(t, fmt.Appendf(nil, text, fieldTypeString, ""))

		for _, method := range firstService(t, result).Methods {
			if method.GoName == "GetStation" && readOnly(method) != want {
				t.Errorf("%s: read-only = %t, want %t", api, !want, want)
			}
		}
	}
}

// firstService returns the service of testFile.
func firstService(t *testing.T, run *protogen.Plugin) *protogen.Service {
	t.Helper()

	for _, service := range run.FilesByPath[testFile].Services {
		return service
	}

	t.Fatal("no service")

	return nil
}

// The schema of a message has the type that the JSON mapping of protobuf
// gives each field. UNSPECIFIED is no value of an enumeration.
func TestMessageSchema(t *testing.T) {
	t.Parallel()

	const want = `{"type":"object","properties":{` +
		`"at":{"type":"string","format":"date-time"},` +
		`"count":{"type":"integer"},` +
		`"isOpen":{"type":"boolean"},` +
		`"kind":{"type":"string","enum":["KIND_A"]},` +
		`"parts":{"type":"array","items":` +
		`{"type":"object","additionalProperties":false},"minItems":1}` +
		`},"additionalProperties":false}`

	// values is the index of the message Values in the file.
	const values = 1

	file := newRun(t, fieldTypeString, "").FilesByPath[testFile]

	result, err := messageSchema(file.Messages[values])
	if err != nil {
		t.Fatal(err)
	}

	got, err := json.Marshal(result)
	if err != nil || string(got) != want {
		t.Errorf("schema = %s, %v, want %s", got, err, want)
	}
}

// A type that no proto uses yet stops the run: a schema that is wrong would
// mislead an agent.
func TestGenerate_unsupportedType(t *testing.T) {
	t.Parallel()

	err := generate(newRun(t, "TYPE_BYTES", ""))
	if !errors.Is(err, plugin.ErrUnsupported) {
		t.Errorf("error = %v, want %v", err, plugin.ErrUnsupported)
	}
}
