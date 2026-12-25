//go:build !functional && !integration

package mcp_test

import (
	"fmt"

	"github.com/evcorehq/ocppapi/mcp"
)

// A server offers each tool to the agent and calls its gRPC method.
func ExampleTools() {
	for _, tool := range mcp.Tools() {
		if tool.Name == "ocpp16_Reset" {
			fmt.Println(tool.Description)
			fmt.Println(tool.Method)
		}
	}
	// Output:
	// Reset asks the Charge Point to reset itself (OCPP 1.6, section 5.14).
	// /ocppapi.ocpp16.command.v1.CommandService/Reset
}
