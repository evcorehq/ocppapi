package main

import (
	"fmt"
	"strings"
)

// The number of parts in the full name of a service:
// "ocppapi.admin.v1.OperatorService" and
// "ocppapi.ocpp16.command.v1.CommandService".
const (
	sharedParts    = 4
	versionedParts = 5
	// versionPart is the place of the OCPP version in that name.
	versionPart = 1
	// lastPart is the place of the service, from the end.
	lastPart = 1
)

// api is a service of the engine.
type api struct {
	// version is the OCPP version in the proto package, for example "ocpp16".
	// It is empty for a service of every version.
	version string
	// service is the name of the service without the word "Service".
	service string
}

// newAPI returns the service with this full proto name.
func newAPI(name string) (api, error) {
	parts := strings.Split(name, ".")
	service, found := strings.CutSuffix(
		parts[len(parts)-lastPart], "Service",
	)

	switch {
	case found && len(parts) == sharedParts:
		return api{version: "", service: service}, nil
	case found && len(parts) == versionedParts:
		return api{version: parts[versionPart], service: service}, nil
	default:
		return api{}, fmt.Errorf("%w: %q", errService, name)
	}
}

// title returns the name of the service for a reader, for example
// "OCPP 2.0.1 Command".
func (a api) title() string {
	switch {
	case a.service == "Operator":
		return "Operators"
	case a.version == "":
		return a.service
	default:
	}

	digits := strings.Split(strings.TrimPrefix(a.version, "ocpp"), "")

	return "OCPP " + strings.Join(digits, ".") + " " + a.service
}

// operationID returns the id of an operation: the name of its MCP tool.
func (a api) operationID(name string) string {
	if a.version == "" {
		return name
	}

	return a.version + "_" + name
}
