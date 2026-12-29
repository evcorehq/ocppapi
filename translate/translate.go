package translate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/internal/schemas"
	"github.com/evcorehq/ocppapi/specjson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// Version is an OCPP version, as the spec writes it.
type Version string

// The versions that a station can speak.
const (
	OCPP16  Version = "1.6"
	OCPP201 Version = "2.0.1"
	OCPP21  Version = "2.1"
)

const (
	// requestSuffix ends the name of a request of the API.
	requestSuffix = "Request"
	// stationID is the field of a request that is not of the spec.
	stationID = "stationId"
	// exchange is the field of a response that is not of the spec.
	exchange protoreflect.Name = "exchange"
)

// ErrAction reports a request that the OCPP version does not have. A gRPC
// server answers FAILED_PRECONDITION.
var ErrAction = errors.New("no such message")

// errResponse reports a message that is no response of the Command API.
var errResponse = errors.New("not a response of the Command API")

// errObject reports a payload that is not one JSON object.
var errObject = errors.New("not one JSON object")

// FieldError reports a field or a value that the OCPP version cannot express,
// or a required field that is not there. A gRPC server answers
// INVALID_ARGUMENT.
type FieldError struct {
	// Version is the OCPP version of the station.
	Version Version
	// Field is the path of the field in the request of the API, for example
	// "chargingProfile.chargingSchedule[0].powerTolerance".
	Field string

	reason error
}

// Error returns the field, the version and what is wrong.
func (e *FieldError) Error() string {
	return fmt.Sprintf("%s: OCPP %s: %v", e.Field, e.Version, e.reason)
}

// Unwrap returns what is wrong.
func (e *FieldError) Unwrap() error {
	return e.reason
}

// failed names the package in an error.
func failed(err error) error {
	return fmt.Errorf("translate: %w", err)
}

// Call is what the engine sends to a station for one request of the API.
type Call struct {
	// Action is the Action of the CALL (OCPP-J 1.6, section 4.2.1; OCPP 2.1
	// Part 4, section 4.2.1).
	Action string
	// Payload is the Payload of the CALL.
	Payload json.RawMessage
	// Omitted holds the path of each required field of the request that the
	// version has no place for.
	Omitted []string

	version Version
	// answer puts the answer of the station in the form of the API. It is
	// nil when the answer has that form.
	answer func(fields) fields
}

// New returns the CALL for a station that speaks version. request is a request
// of [github.com/evcorehq/ocppapi/command]. Its station id is not in the CALL.
//
// The error wraps [ErrAction] or is a [*FieldError].
func New(version Version, request proto.Message) (*Call, error) {
	action := strings.TrimSuffix(
		string(request.ProtoReflect().Descriptor().Name()), requestSuffix,
	)

	content, err := fieldsOf(request)

	fault, isField := errors.AsType[*specjson.Error](err)
	if isField {
		return nil, &FieldError{
			Version: version, Field: fault.Field, reason: fault.Unwrap(),
		}
	}

	if err != nil {
		return nil, failed(err)
	}

	call := &Call{
		Action: action, Payload: nil, Omitted: nil,
		version: version, answer: nil,
	}

	if version == OCPP16 {
		content, err = call.toOCPP16(content)
		if err != nil {
			return nil, err
		}
	}

	call.Payload, err = encode(content)
	if err != nil {
		return nil, failed(err)
	}

	if version == OCPP16 {
		return call, nil
	}

	return call.checked()
}

// Response sets response, the response of the request in the API, from the
// Payload of the station's CALLRESULT. It also sets the field exchange of the
// response.
//
// The caller has checked the payload with the message library of the version.
func (c *Call) Response(payload []byte, response proto.Message) error {
	text, err := c.toAPI(payload)
	if err != nil {
		return failed(fmt.Errorf("answer: %w", err))
	}

	reflected := response.ProtoReflect()

	field := reflected.Descriptor().Fields().ByName(exchange)
	if field == nil {
		return failed(fmt.Errorf(
			"%w: %s", errResponse, reflected.Descriptor().FullName(),
		))
	}

	err = specjson.Unmarshal(text, response)
	if err != nil {
		return failed(fmt.Errorf("answer: %w", err))
	}

	shown := &command.Exchange{
		OcppVersion: string(c.version),
		Action:      c.Action,
		Request:     string(c.Payload),
		Response:    string(payload),
		Omitted:     c.Omitted,
	}

	reflected.Set(field, protoreflect.ValueOfMessage(shown.ProtoReflect()))

	return nil
}

// toAPI returns the Payload of a CALLRESULT in the form of the API.
//
// It decodes and encodes every payload. The library of the version accepted the
// answer, and the station has run the command. So a name that is twice, or half
// of a surrogate pair, must not hide the answer from the caller, as it would in
// [specjson.Unmarshal].
func (c *Call) toAPI(payload []byte) ([]byte, error) {
	content, err := decode(payload)
	if err != nil {
		return nil, err
	}

	if c.answer != nil {
		content = c.answer(content)
	}

	return encode(content)
}

// checked returns the call when the official schema of OCPP 2.x accepts its
// payload.
func (c *Call) checked() (*Call, error) {
	err := schemas.CheckRequest(string(c.version), c.Action, c.Payload)

	var fault *schemas.Error

	switch {
	case errors.As(err, &fault):
		return nil, &FieldError{
			Version: c.version, Field: fault.Field, reason: fault.Kind,
		}
	case errors.Is(err, schemas.ErrNoSchema):
		return nil, c.noAction()
	case err != nil:
		return nil, failed(err)
	default:
		return c, nil
	}
}

// noAction returns the error of a message that the version does not have.
func (c *Call) noAction() error {
	return fmt.Errorf("%s: OCPP %s: %w", c.Action, c.version, ErrAction)
}

// fields is a JSON object. A number is a json.Number, so it keeps its digits.
type fields = map[string]any

// fieldsOf returns the fields of a request, without the station id.
func fieldsOf(request proto.Message) (fields, error) {
	text, err := specjson.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}

	content, err := decode(text)
	delete(content, stationID)

	return content, err
}

func decode(text []byte) (fields, error) {
	var content fields

	decoder := json.NewDecoder(bytes.NewReader(text))
	decoder.UseNumber()

	err := decoder.Decode(&content)
	if err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}

	_, err = decoder.Token()
	if content == nil || !errors.Is(err, io.EOF) {
		return nil, errObject
	}

	return content, nil
}

func encode(content fields) (json.RawMessage, error) {
	var text bytes.Buffer

	// A text goes to the station as the caller gave it: no escape of "<".
	encoder := json.NewEncoder(&text)
	encoder.SetEscapeHTML(false)

	err := encoder.Encode(content)
	if err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}

	return bytes.TrimSpace(text.Bytes()), nil
}
