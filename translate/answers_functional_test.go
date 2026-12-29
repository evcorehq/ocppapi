//go:build !unit && !integration

package translate_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/specjson"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

const (
	directory = "../internal/schemas/ocpp16/"
	suffix    = "Response.json"
)

// statuses returns the statuses that the official schema of an OCPP 1.6
// response allows. It is empty when the response has no status.
func statuses(t *testing.T, file string) []string {
	t.Helper()

	text, err := os.ReadFile(filepath.Clean(file))
	if err != nil {
		t.Fatal(err)
	}

	type property struct {
		Reference string   `json:"$ref"`
		Enum      []string `json:"enum"`
	}

	schema := new(struct {
		Properties  map[string]property `json:"properties"`
		Definitions map[string]property `json:"definitions"`
	})

	err = json.Unmarshal(text, schema)
	if err != nil {
		t.Fatal(err)
	}

	status := schema.Properties["status"]
	if status.Reference == "" {
		return status.Enum
	}

	const prefix = "#/definitions/"

	return schema.Definitions[status.Reference[len(prefix):]].Enum
}

// names gives the message of the API for each action of OCPP 1.6 with another
// name.
func names() map[string]string {
	return map[string]string{
		"RemoteStartTransaction": "RequestStartTransaction",
		"RemoteStopTransaction":  "RequestStopTransaction",
		"SignedUpdateFirmware":   "UpdateFirmware",
		"ExtendedTriggerMessage": "TriggerMessage",
	}
}

// answers returns the names of the messages whose answer comes from the
// station. The other answers with a status are those of the CSMS.
func answers(t *testing.T) []string {
	t.Helper()

	files, err := filepath.Glob(directory + "*" + suffix)
	if err != nil || files == nil {
		t.Fatalf("no schemas: %v", err)
	}

	names := make([]string, len(files))
	for index, file := range files {
		names[index] = strings.TrimSuffix(filepath.Base(file), suffix)
	}

	return slices.DeleteFunc(names, func(name string) bool {
		return name == "BootNotification" || name == "SignCertificate"
	})
}

// The API can say every status that a station of OCPP 1.6 can answer.
func TestResponse_everyStatus(t *testing.T) {
	t.Parallel()

	for _, action := range answers(t) {
		t.Run(action, func(t *testing.T) {
			t.Parallel()

			for _, status := range statuses(t, directory+action+suffix) {
				checkStatus(t, action, status)
			}
		})
	}
}

func checkStatus(t *testing.T, action, status string) {
	t.Helper()

	name, renamed := names()[action]
	if !renamed {
		name = action
	}

	kind, err := protoregistry.GlobalTypes.FindMessageByName(
		command.File_ocppapi_command_v1_command_proto.Package().Append(
			protoreflect.Name(name + "Response"),
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	err = specjson.Unmarshal(
		[]byte(`{"status":"`+status+`"}`), kind.New().Interface(),
	)
	if err != nil {
		t.Errorf("%s: %v", status, err)
	}
}
