//go:build !functional && !integration

package admin_test

import (
	"slices"
	"testing"

	"github.com/evcorehq/ocppapi/admin"
	"github.com/evcorehq/ocppapi/internal/testutil"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// One service manages stations and their credentials, the other one operators
// and their tokens. Neither does anything else.
func TestServices_operations(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		file protoreflect.FileDescriptor
		want []string
	}{
		{admin.File_ocppapi_admin_v1_admin_proto, []string{
			"CreateStation", "GetStation", "ListStations",
			"SetSecurityProfile", "SetAuthorizationKey",
			"SetCertificateSubject", "DeleteStation",
		}},
		{admin.File_ocppapi_admin_v1_operator_proto, []string{
			"CreateOperator", "GetOperator", "ListOperators",
			"RenameOperator", "SetOperatorDecider", "ReplaceOperatorToken",
			"DeleteOperator",
		}},
	} {
		got := testutil.MethodNames(t, test.file)
		if !slices.Equal(got, test.want) {
			t.Errorf("%s = %v, want %v", test.file.Path(), got, test.want)
		}
	}
}

// Every field with a password or a token carries debug_redact, so that a tool
// that prints a message can hide it (A01.FR.09). Only these messages have one:
// Station and Operator never show a secret.
func TestSecrets_redacted(t *testing.T) {
	t.Parallel()

	passwords := []protoreflect.Name{
		"CreateStationRequest", "CreateStationResponse",
		"SetAuthorizationKeyRequest", "SetAuthorizationKeyResponse",
	}

	for name, test := range map[protoreflect.Name]struct {
		file protoreflect.FileDescriptor
		want []protoreflect.Name
	}{
		"authorization_key": {
			admin.File_ocppapi_admin_v1_admin_proto, passwords,
		},
		"basic_auth_password": {
			admin.File_ocppapi_admin_v1_admin_proto, passwords,
		},
		"api_token": {
			admin.File_ocppapi_admin_v1_operator_proto,
			[]protoreflect.Name{
				"CreateOperatorResponse", "ReplaceOperatorTokenResponse",
			},
		},
	} {
		got := redacted(t, test.file, name)
		if !slices.Equal(got, test.want) {
			t.Errorf("%s is in %v, want %v", name, got, test.want)
		}
	}
}

// redacted returns the messages with the field, and checks that each one has
// the option debug_redact.
func redacted(
	t *testing.T, file protoreflect.FileDescriptor, name protoreflect.Name,
) []protoreflect.Name {
	t.Helper()

	var found []protoreflect.Name

	for index := range file.Messages().Len() {
		message := file.Messages().Get(index)

		field := message.Fields().ByName(name)
		if field == nil {
			continue
		}

		found = append(found, message.Name())

		options, isField := field.Options().(*descriptorpb.FieldOptions)
		if !isField || !options.GetDebugRedact() {
			t.Errorf("%s has no debug_redact", field.FullName())
		}
	}

	return found
}

// A caller that forgets the security profile must not set it to 0, the one
// without a password. So the server can tell that it was not sent.
func TestSetSecurityProfile_profileHasPresence(t *testing.T) {
	t.Parallel()

	field := new(admin.SetSecurityProfileRequest).ProtoReflect().Descriptor().
		Fields().ByName("security_profile")
	if !field.HasPresence() {
		t.Errorf("%s has no presence", field.FullName())
	}
}
