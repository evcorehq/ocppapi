package specjson

import (
	"errors"
	"fmt"
	"strings"
)

// Error is a JSON text that a message cannot hold.
type Error struct {
	// Field is the path of the field that is wrong, for example
	// "idToken.type" or "getVariableData[0].component". It is empty when the
	// text as a whole is wrong: it is not one JSON object, it is not UTF-8, or
	// it has half of a surrogate pair.
	Field string

	err error
}

// Error returns the path of the field and what is wrong with it.
func (e *Error) Error() string {
	if e.Field == "" {
		return e.err.Error()
	}

	return e.Field + ": " + e.err.Error()
}

// Unwrap returns what is wrong with the field.
func (e *Error) Unwrap() error {
	return e.err
}

// inField puts the name of a field before the path of an error.
func inField(name string, err error) error {
	var inner *Error
	if !errors.As(err, &inner) {
		return &Error{Field: name, err: err}
	}

	if !strings.HasPrefix(inner.Field, "[") {
		name += "."
	}

	return &Error{Field: name + inner.Field, err: inner.err}
}

// inItem puts the index of an item before the path of an error.
func inItem(index int, err error) error {
	return inField(fmt.Sprintf("[%d]", index), err)
}
