// Package plugin holds what the protoc plugins of this module share: how they
// read a comment, refuse a type and write a JSON file.
package plugin

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"google.golang.org/protobuf/compiler/protogen"
)

// ErrUnsupported is the error of a field type that a plugin does not know.
var ErrUnsupported = errors.New("unsupported field type")

// Unsupported returns the error of a field whose type a plugin does not know.
func Unsupported(field *protogen.Field) error {
	return fmt.Errorf("%w: %s", ErrUnsupported, field.Desc.FullName())
}

// Text returns a comment without its line breaks inside a paragraph.
func Text(comment protogen.Comments) string {
	paragraphs := strings.Split(strings.TrimSpace(string(comment)), "\n\n")
	for i, paragraph := range paragraphs {
		paragraphs[i] = strings.Join(strings.Fields(paragraph), " ")
	}

	return strings.Join(paragraphs, "\n\n")
}

// WriteJSON adds a file with the value as indented JSON to the run.
func WriteJSON(run *protogen.Plugin, name string, value any) error {
	var text bytes.Buffer

	encoder := json.NewEncoder(&text)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")

	err := encoder.Encode(value)
	if err != nil {
		return fmt.Errorf("encode %s: %w", name, err)
	}

	_, err = run.NewGeneratedFile(name, "").Write(text.Bytes())
	if err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}

	return nil
}
