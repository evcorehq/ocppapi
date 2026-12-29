//go:build !functional && !integration

package mcp_test

import (
	"fmt"

	"github.com/evcorehq/ocppapi/mcp"
)

// A server offers each tool to the agent and calls its gRPC method.
func ExampleTools() {
	for _, tool := range mcp.Tools() {
		if tool.Name == "Reset" {
			fmt.Println(tool.Method)
		}
	}
	// Output:
	// /ocppapi.command.v1.CommandService/Reset
}
