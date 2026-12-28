//go:build !functional && !integration

package openapi_test

import (
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocppapi/openapi"
)

// Read the document. To serve it, write Document() as the body of an HTTP
// response with the content type application/json.
func ExampleDocument() {
	var document struct {
		Swagger string         `json:"swagger"`
		Paths   map[string]any `json:"paths"`
	}

	err := json.Unmarshal(openapi.Document(), &document)
	if err != nil {
		fmt.Println(err)

		return
	}

	_, hasStations := document.Paths["/v1/stations"]
	fmt.Println("OpenAPI", document.Swagger, hasStations)
	// Output:
	// OpenAPI 2.0 true
}
