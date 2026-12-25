// Package openapi holds the OpenAPI document of the REST API that the engine
// serves: the Administration API and the APIs of each OCPP version. The
// document is OpenAPI 2.0, in JSON. "make proto" generates it from the protos
// and from the paths in proto/http.yaml, so it cannot differ from the gRPC
// API.
package openapi

import _ "embed" // The document is part of the program.

//go:embed ocppapi.swagger.json
var document string

// Document returns the OpenAPI document. A program serves it so that a client
// can discover the REST API.
func Document() []byte {
	return []byte(document)
}
