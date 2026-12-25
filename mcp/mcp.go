package mcp

import (
	_ "embed" // The definitions are part of the program.
	"encoding/json"
)

//go:embed tools.json
var definitions []byte

// Tool is the definition of one tool.
type Tool struct {
	// Name is the name of the tool, unique among all tools.
	Name string `json:"name"`
	// Description says what the tool does, for the agent.
	Description string `json:"description"`
	// InputSchema is the JSON Schema of the arguments: the JSON form of the
	// request message of Method.
	InputSchema json.RawMessage `json:"inputSchema"`
	// ReadOnly says that the tool changes nothing in the engine and sends
	// nothing to a station.
	ReadOnly bool `json:"readOnly"`
	// Method is the full name of the gRPC method that the tool calls, for
	// example "/ocppapi.admin.v1.AdministrationService/GetStation".
	Method string `json:"method"`
}

// Tools returns the definition of every tool, ordered by proto file and then
// as the proto gives them. The caller may change the result.
func Tools() []Tool {
	var tools []Tool

	// The tests check that the generated file decodes.
	_ = json.Unmarshal(definitions, &tools)

	return tools
}
