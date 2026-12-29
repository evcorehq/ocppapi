package specjson

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"unicode/utf8"
)

var (
	errTwice     = errors.New("a name is twice in one object")
	errSurrogate = errors.New("half of a surrogate pair")
)

// wholePairs matches JSON where the escape of a surrogate is always one of a
// pair (RFC 8259, section 7): a high one, D800 to DBFF, and then a low one,
// DC00 to DFFF.
var wholePairs = regexp.MustCompile(
	`(?is)^([^\\]|\\[^u]|\\u([^d].|d[0-7])..|\\ud[89ab]..\\ud[c-f]..)*$`,
)

// checkText refuses a text that the decoder of Go changes in silence: it
// replaces a wrong byte and half of a surrogate pair, and it keeps only the
// last of two values with one name.
func checkText(text []byte) error {
	if !utf8.Valid(text) {
		return errUTF8
	}

	if bytes.Contains(text, []byte(`\u`)) && !wholePairs.Match(text) {
		return errSurrogate
	}

	return checkNames(text)
}

// checkNames refuses a name that is twice in one object, with the path of the
// field, and a text that is not JSON.
func checkNames(text []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(text))
	decoder.UseNumber()

	place := place{{names: nil, name: "", items: none, isValue: true}}

	for {
		token, err := decoder.Token()

		switch {
		case errors.Is(err, io.EOF):
			return nil
		case err != nil:
			return errObject
		default:
		}

		err = place.pass(token)
		if err != nil {
			return err
		}
	}
}

// one is the distance from the end to the last container, and from the start to
// the first container after the text itself.
const one = 1

// container is an object or a list that is open.
type container struct {
	// names holds the names of an object. It is nil for a list.
	names map[string]bool
	// name is the last name of an object.
	name string
	// items is the number of values that have started.
	items int
	// isValue tells that the next token is a value, not a name.
	isValue bool
}

// place is where a token of a JSON text is: the text, and then the objects and
// lists around the token, from the outside to the inside.
type place []container

// pass goes past the token.
func (p *place) pass(token json.Token) error {
	inside := &(*p)[len(*p)-one]

	switch {
	case token == json.Delim('}'), token == json.Delim(']'):
		*p = (*p)[:len(*p)-one]

		return nil
	case !inside.isValue:
		return p.passName(inside, fmt.Sprint(token))
	default:
	}

	inside.items++
	inside.isValue = inside.names == nil

	switch token {
	case json.Delim('{'):
		*p = append(*p, container{
			names: map[string]bool{}, name: "", items: none, isValue: false,
		})
	case json.Delim('['):
		*p = append(*p, container{
			names: nil, name: "", items: none, isValue: true,
		})
	default:
	}

	return nil
}

// passName goes past a name of the object.
func (p *place) passName(object *container, name string) error {
	if object.names[name] {
		return p.at(&Error{Field: name, err: errTwice})
	}

	object.names[name] = true
	object.name = name
	object.isValue = true

	return nil
}

// at puts the path of the innermost object before the path of an error.
func (p *place) at(err error) error {
	for _, around := range slices.Backward((*p)[one : len(*p)-one]) {
		if around.names == nil {
			err = inItem(around.items-one, err)
		} else {
			err = inField(around.name, err)
		}
	}

	return err
}
