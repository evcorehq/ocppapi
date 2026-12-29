package specjson

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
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

// checkNames refuses a name that is twice in one object, and a text that is not
// JSON.
func checkNames(text []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(text))
	decoder.UseNumber()

	place := &place{open: []names{nil}, isValue: false}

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

// names holds the names of an object. It is nil for a list.
type names map[string]bool

// place is where a token of a JSON text is.
type place struct {
	// open has the objects and lists around the token.
	open []names
	// isValue tells that the next token of an object is a value.
	isValue bool
}

// pass goes past the token.
func (p *place) pass(token json.Token) error {
	switch token {
	case json.Delim('{'):
		p.open = append(p.open, names{})
		p.isValue = false
	case json.Delim('['):
		p.open = append(p.open, nil)
	case json.Delim('}'), json.Delim(']'):
		_, p.open = p.leave()
		p.isValue = false
	default:
		object, _ := p.leave()

		return p.passText(object, token)
	}

	return nil
}

// leave returns the last of open, and the others.
func (p *place) leave() (names, []names) {
	const one = 1

	last := len(p.open) - one

	return p.open[last], p.open[:last]
}

// passText goes past a name or a value that is neither an object nor a list.
func (p *place) passText(object names, token json.Token) error {
	if object == nil {
		return nil
	}

	name, isText := token.(string)
	if isText && !p.isValue {
		if object[name] {
			return fmt.Errorf("%w: %q", errTwice, name)
		}

		object[name] = true
	}

	p.isValue = !p.isValue

	return nil
}
