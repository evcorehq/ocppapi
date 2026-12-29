package main

import (
	"fmt"
	"strings"
)

// titleOf returns the name of a service for a reader. name is the full proto
// name, for example "ocppapi.command.v1.CommandService".
func titleOf(name string) (string, error) {
	service, found := strings.CutSuffix(
		name[strings.LastIndex(name, ".")+len("."):], "Service",
	)

	switch {
	case !found || service == "":
		return "", fmt.Errorf("%w: %q", errService, name)
	case service == "Operator":
		return "Operators", nil
	default:
		return service, nil
	}
}
