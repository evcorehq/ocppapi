package main

import "encoding/json"

// swagger is the part of OpenAPI 2.0 that protoc-gen-openapiv2 writes for the
// protos of this module. The decoder refuses any other field, so a new one
// cannot get lost.
type swagger struct {
	Swagger     string                                `json:"swagger"`
	Info        json.RawMessage                       `json:"info"`
	Tags        []tag                                 `json:"tags"`
	Consumes    []string                              `json:"consumes"`
	Produces    []string                              `json:"produces"`
	Paths       map[string]map[string]swaggerEndpoint `json:"paths"`
	Definitions map[string]json.RawMessage            `json:"definitions"`
}

// swaggerEndpoint is an operation of OpenAPI 2.0.
type swaggerEndpoint struct {
	Summary     string                     `json:"summary"`
	Description string                     `json:"description"`
	OperationID string                     `json:"operationId"`
	Responses   map[string]swaggerResponse `json:"responses"`
	Parameters  []swaggerParameter         `json:"parameters"`
	Tags        []string                   `json:"tags"`
}

// swaggerResponse is a response of OpenAPI 2.0.
type swaggerResponse struct {
	Description string          `json:"description"`
	Schema      json.RawMessage `json:"schema"`
}

// swaggerParameter is a parameter of OpenAPI 2.0: the body, or a value in the
// path or the query.
type swaggerParameter struct {
	Name        string          `json:"name"`
	In          string          `json:"in"`
	Description string          `json:"description"`
	Required    bool            `json:"required"`
	Type        string          `json:"type"`
	Format      string          `json:"format"`
	Schema      json.RawMessage `json:"schema"`
}

// tag groups operations, in both versions of OpenAPI.
type tag struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// openAPI is an OpenAPI 3.1 document.
type openAPI struct {
	OpenAPI    string                         `json:"openapi"`
	Info       json.RawMessage                `json:"info"`
	Servers    []server                       `json:"servers"`
	Security   []map[string][]string          `json:"security"`
	Tags       []tag                          `json:"tags"`
	Paths      map[string]map[string]endpoint `json:"paths"`
	Components components                     `json:"components"`
}

// server is an address that serves the API.
type server struct {
	URL         string                    `json:"url"`
	Description string                    `json:"description"`
	Variables   map[string]serverVariable `json:"variables"`
}

// serverVariable is a part of the address that the reader fills in.
type serverVariable struct {
	Enum        []string `json:"enum,omitempty"`
	Default     string   `json:"default"`
	Description string   `json:"description"`
}

// components holds what the rest of the document refers to.
type components struct {
	Schemas         map[string]json.RawMessage `json:"schemas"`
	SecuritySchemes map[string]securityScheme  `json:"securitySchemes"`
}

// securityScheme is a way to prove who the caller is.
type securityScheme struct {
	Type        string `json:"type"`
	Scheme      string `json:"scheme"`
	Description string `json:"description"`
}

// endpoint is an operation of OpenAPI 3.1.
type endpoint struct {
	Tags        []string            `json:"tags"`
	Summary     string              `json:"summary"`
	Description string              `json:"description,omitempty"`
	OperationID string              `json:"operationId"`
	Parameters  []parameter         `json:"parameters,omitempty"`
	RequestBody *body               `json:"requestBody,omitempty"`
	Responses   map[string]response `json:"responses"`
}

// parameter is a value in the path or the query.
type parameter struct {
	Name        string      `json:"name"`
	In          string      `json:"in"`
	Description string      `json:"description,omitempty"`
	Required    bool        `json:"required,omitempty"`
	Schema      valueSchema `json:"schema"`
}

// valueSchema is the schema of a parameter.
type valueSchema struct {
	Type   string `json:"type"`
	Format string `json:"format,omitempty"`
}

// body is the body of a request.
type body struct {
	Required bool             `json:"required"`
	Content  map[string]media `json:"content"`
}

// response is an answer to a request.
type response struct {
	Description string           `json:"description"`
	Content     map[string]media `json:"content"`
}

// media is a body in one format.
type media struct {
	Schema json.RawMessage `json:"schema"`
}
