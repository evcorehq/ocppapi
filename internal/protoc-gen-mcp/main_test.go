//go:build !functional && !integration

package main

import (
	"errors"
	"fmt"
	"testing"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/types/pluginpb"
)

// run is a run of the plugin for a service with a unary RPC and a stream. The
// verbs are the type of the only field of the request and its comment.
const run = `
file_to_generate: "example.proto"
proto_file {
  name: "example.proto"
  package: "ocppapi.ocpp21.data.v1"
  syntax: "proto3"
  options { go_package: "example.com/data;data" }
  message_type {
    name: "Request"
    field {
      name: "station_id" json_name: "stationId" number: 1
      label: LABEL_OPTIONAL type: %s
    }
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

// plugin returns the run with a field of the type with the comment.
func plugin(t *testing.T, fieldType, comment string) *protogen.Plugin {
	t.Helper()

	request := new(pluginpb.CodeGeneratorRequest)

	err := prototext.Unmarshal(
		fmt.Appendf(nil, run, fieldType, comment), request)
	if err != nil {
		t.Fatal(err)
	}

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

	result := plugin(t, "TYPE_STRING",
		" Required. The station\n identity.\n\n Second paragraph.\n")

	err := generate(result)
	if err != nil {
		t.Fatal(err)
	}

	const want = `[
  {
    "name": "ocpp21_GetStation",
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

	for _, file := range result.Response().GetFile() {
		if file.GetName() != outputFile || file.GetContent() != want {
			t.Errorf("%s = %s, want %s",
				file.GetName(), file.GetContent(), want)
		}
	}
}

// A type that no proto uses yet stops the run: a schema that is wrong would
// mislead an agent.
func TestGenerate_unsupportedType(t *testing.T) {
	t.Parallel()

	err := generate(plugin(t, "TYPE_BYTES", ""))
	if !errors.Is(err, errUnsupported) {
		t.Errorf("error = %v, want %v", err, errUnsupported)
	}
}
