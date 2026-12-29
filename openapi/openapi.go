// Package openapi holds the OpenAPI document of the REST API that the engine
// serves: the Administration, Command, Events and Data APIs. The document is
// OpenAPI 3.1, in JSON. "make proto" generates it from the protos
// and from the paths in proto/http.yaml, so it cannot differ from the gRPC
// API.
//
// The id of an operation is the name of its MCP tool, for example GetStation
// or Reset. Each API has its own tag, for example "Command".
//
// https://evcorehq.github.io/ocppapi/rest.html shows the document.
package openapi

import _ "embed" // The document is part of the program.

//go:embed ocppapi.json
var document string

// Document returns the OpenAPI document. A program serves it so that a client
// can discover the REST API.
func Document() []byte {
	return []byte(document)
}
