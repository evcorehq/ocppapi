//go:build !unit && !integration

package openapi_test

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocppapi/openapi"
)

// described is a schema with a description.
type described struct {
	Description string               `json:"description"`
	Properties  map[string]described `json:"properties"`
}

// fieldComments returns the comments of the fields in the text of a proto. A
// comment of more than one line is one text, as in the document.
func fieldComments(proto string) []string {
	const mark = "  // "

	var (
		comments []string
		lines    []string
	)

	for line := range strings.Lines(proto) {
		text, isComment := strings.CutPrefix(line, mark)
		if isComment {
			lines = append(lines, strings.TrimSpace(text))

			continue
		}

		comments = append(comments, strings.Join(lines, " "))
		lines = nil
	}

	return comments
}

// callError returns the schema of the CallError in the document.
func callError(t *testing.T) described {
	t.Helper()

	var document map[string]json.RawMessage

	err := json.Unmarshal(openapi.Document(), &document)
	if err != nil {
		t.Fatal(err)
	}

	var parts map[string]map[string]described

	err = json.Unmarshal(document["components"], &parts)
	if err != nil {
		t.Fatal(err)
	}

	return parts["schemas"]["command.CallError"]
}

// The document describes the detail of an ABORTED command, with the texts of
// its proto. The generator has its own copy of them.
func TestDocument_callError(t *testing.T) {
	t.Parallel()

	proto, err := os.ReadFile("../proto/ocppapi/command/v1/command.proto")
	if err != nil {
		t.Fatal(err)
	}

	comments := fieldComments(string(proto))

	const fields = 3

	got := callError(t)
	if got.Description == "" || len(got.Properties) != fields {
		t.Errorf("got %+v", got)
	}

	for name, property := range got.Properties {
		// In the document, the text of a JSON object is a string.
		comment := strings.ReplaceAll(
			property.Description, "in a string", "as text",
		)
		if !slices.Contains(comments, comment) {
			t.Errorf("%s: %q is not the comment of the proto", name, comment)
		}
	}
}
