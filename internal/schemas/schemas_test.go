//go:build !functional && !integration

package schemas_test

import (
	"errors"
	"testing"

	"github.com/evcorehq/ocppapi/internal/schemas"
)

const (
	version16  = "1.6"
	version201 = "2.0.1"
	reset      = "Reset"
)

// checked is a request and what is wrong with it.
type checked struct {
	version string
	action  string
	payload string
	field   string
	kind    error
}

func TestCheckRequest(t *testing.T) {
	t.Parallel()

	for name, entry := range map[string]checked{
		"valid 1.6": {version16, reset, `{"type":"Soft"}`, "", nil},
		"number above float64": {
			"2.1", "CostUpdated",
			`{"totalCost":1e400,"transactionId":"T1"}`, "", nil,
		},
		"valid 2.0.1, any customData": {
			version201, reset,
			`{"type":"OnIdle","customData":{"vendorId":"v","x":1}}`, "", nil,
		},
		"text after the object": {
			version16, reset, `{"type":"Soft"} x`, "", schemas.ErrPayload,
		},
		"unknown field": {
			"2.1", reset, `{"type":"OnIdle","evse":1}`, "evse",
			schemas.ErrUnknown,
		},
		"value of 2.1 only": {
			version201, reset, `{"type":"ImmediateAndResume"}`, "type",
			schemas.ErrValue,
		},
		"required field in a list": {
			version201, "GetVariables",
			`{"getVariableData":[{"component":{"name":"a"}}]}`,
			"getVariableData[0].variable", schemas.ErrRequired,
		},
		"action of 2.1 only": {
			version201, "ClearTariffs", `{}`, "", schemas.ErrNoSchema,
		},
		"no version": {"2.2", reset, `{}`, "", schemas.ErrNoSchema},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkRequest(t, entry)
		})
	}
}

func checkRequest(t *testing.T, entry checked) {
	t.Helper()

	err := schemas.CheckRequest(
		entry.version, entry.action, []byte(entry.payload),
	)
	if !errors.Is(err, entry.kind) {
		t.Fatalf("got %v, want %v", err, entry.kind)
	}

	fault, ok := errors.AsType[*schemas.Error](err)
	if ok && fault.Field != entry.field {
		t.Errorf("field %q, want %q", fault.Field, entry.field)
	}
}

func TestCheckRequest_payload(t *testing.T) {
	t.Parallel()

	err := schemas.CheckRequest(version16, reset, []byte("{"))
	if err == nil {
		t.Error("no error")
	}
}
