//go:build !functional && !integration

package admin_test

import (
	"slices"
	"testing"

	"github.com/evcorehq/ocppapi/admin"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// The service manages stations and their credentials, and nothing else.
func TestAdministrationService_operations(t *testing.T) {
	t.Parallel()

	methods := admin.File_ocppapi_admin_v1_admin_proto.Services().
		ByName("AdministrationService").Methods()
	got := make([]string, methods.Len())

	for i := range got {
		got[i] = string(methods.Get(i).Name())
	}

	want := []string{
		"CreateStation", "GetStation", "ListStations", "SetSecurityProfile",
		"SetAuthorizationKey", "SetCertificateSubject", "DeleteStation",
	}

	if !slices.Equal(got, want) {
		t.Errorf("AdministrationService = %v, want %v", got, want)
	}
}

// The operator service manages operators and their tokens.
func TestOperatorService_operations(t *testing.T) {
	t.Parallel()

	methods := admin.File_ocppapi_admin_v1_operator_proto.Services().
		ByName("OperatorService").Methods()
	got := make([]string, methods.Len())

	for i := range got {
		got[i] = string(methods.Get(i).Name())
	}

	want := []string{
		"CreateOperator", "GetOperator", "ListOperators", "RenameOperator",
		"SetOperatorDecider", "ReplaceOperatorToken", "DeleteOperator",
	}

	if !slices.Equal(got, want) {
		t.Errorf("OperatorService = %v, want %v", got, want)
	}
}

// Every field with an API token carries debug_redact, and Operator has no
// such field: the engine keeps only a hash.
func TestAPIToken_redacted(t *testing.T) {
	t.Parallel()

	const token protoreflect.Name = "api_token"

	messages := admin.File_ocppapi_admin_v1_operator_proto.Messages()
	for i := range messages.Len() {
		field := messages.Get(i).Fields().ByName(token)
		if field == nil {
			continue
		}

		options, isField := field.Options().(*descriptorpb.FieldOptions)
		if !isField || !options.GetDebugRedact() {
			t.Errorf("%s has no debug_redact", field.FullName())
		}
	}

	if messages.ByName("Operator").Fields().ByName(token) != nil {
		t.Error("Operator must not carry the token")
	}
}

// Every field with a password carries debug_redact, so that a tool that
// prints a message can hide it, and Station has no such field (OCPP 1.6
// Security Whitepaper, A01.FR.08 and A01.FR.09).
func TestAuthorizationKey_redacted(t *testing.T) {
	t.Parallel()

	const key protoreflect.Name = "authorization_key"

	messages := admin.File_ocppapi_admin_v1_admin_proto.Messages()
	for i := range messages.Len() {
		field := messages.Get(i).Fields().ByName(key)
		if field == nil {
			continue
		}

		options, isField := field.Options().(*descriptorpb.FieldOptions)
		if !isField || !options.GetDebugRedact() {
			t.Errorf("%s has no debug_redact", field.FullName())
		}
	}

	if messages.ByName("Station").Fields().ByName(key) != nil {
		t.Error("Station must not carry the password")
	}
}
