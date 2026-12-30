package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

const (
	// callError and status are the names of the schemas of an error.
	callError = "command.CallError"
	status    = "google.rpc.Status"
	// callErrorSchema is the schema of a CallError. The generator writes no
	// schema for it, because no path of the document refers to it.
	callErrorSchema = `{
  "type": "object",
  "description": "CallError is the CALLERROR of a station. It is the item of ` +
		"`details`" + ` in the error of a command with the code ABORTED.",
  "properties": {
    "errorCode": {
      "type": "string",
      "description": "The error code (Part 4, section 4.3), for example ` +
		`\"NotSupported\"."
    },
    "errorDescription": {
      "type": "string",
      "description": "The error description. Empty when the Charging Station ` +
		`gave none."
    },
    "errorDetails": {
      "type": "string",
      "description": "The error details, a JSON object in a string. \"{}\" ` +
		`when there are none, or when they are longer than 4 KiB."
    }
  }
}`
	// streamError is the schema of an error of a stream. Before the stream
	// starts, it is the status. After that, grpc-gateway puts the status in an
	// object, as each message of the stream.
	streamError = `{"anyOf":[%[1]s,{"type":"object",` +
		`"properties":{"error":%[1]s},"required":["error"]}]}`
)

// errorResponse returns the OpenAPI 3.1 form of the error of an operation,
// with the schema of the status.
func errorResponse(
	operation swaggerEndpoint,
	schema json.RawMessage,
) response {
	if !isStream(operation) {
		return response{
			Description: "An error: a gRPC status, in JSON.",
			Content:     content(schema),
		}
	}

	return response{
		Description: "An error: a gRPC status, or an object with it.",
		Content:     content(fmt.Appendf(nil, streamError, schema)),
	}
}

// isStream reports whether the operation answers with a stream.
func isStream(source swaggerEndpoint) bool {
	return strings.HasSuffix(source.Responses[statusOK].Description, streamMark)
}
