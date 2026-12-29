//go:build !functional && !integration

package openapi_test

import (
	"encoding/json"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/mcp"
	"github.com/evcorehq/ocppapi/openapi"
	"github.com/evcorehq/ocppapi/translate"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoregistry"
)

// The HTTP methods in the document.
const (
	get  = "get"
	put  = "put"
	del  = "delete"
	post = "post"
)

// document is the part of the OpenAPI document that the tests read.
type document struct {
	Info     map[string]any                  `json:"info"`
	Security []map[string][]string           `json:"security"`
	Tags     []map[string]string             `json:"tags"`
	Paths    map[string]map[string]operation `json:"paths"`
}

// operation is the part of an operation that the tests read.
type operation struct {
	ID          string   `json:"operationId"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
}

// read returns the OpenAPI document.
func read(t *testing.T) document {
	t.Helper()

	var result document

	err := json.Unmarshal(openapi.Document(), &result)
	if err != nil {
		t.Fatal(err)
	}

	return result
}

func TestDocument_title(t *testing.T) {
	t.Parallel()

	if got := read(t).Info["title"]; got != "evcore OCPP engine API" {
		t.Errorf("title = %v", got)
	}
}

// The Administration API has the usual REST methods on a station. The Data
// and Events APIs only read.
func TestDocument_stations(t *testing.T) {
	t.Parallel()

	const (
		station      = "/v1/stations/{stationId}"
		transactions = station + "/transactions"
	)

	paths := read(t).Paths

	for path, want := range map[string][]string{
		"/v1/stations":                               {get, post},
		"/v1/stations/{stationId}":                   {del, get},
		"/v1/stations/{stationId}/security-profile":  {put},
		"/v1/stations/{stationId}/authorization-key": {post},
		station + "/certificate-subject":             {put},
		"/v1/operators":                              {get, post},
		"/v1/operators/{operatorId}":                 {del, get},
		"/v1/operators/{operatorId}/name":            {put},
		"/v1/operators/{operatorId}/decider":         {put},
		"/v1/operators/{operatorId}/token":           {post},
		"/v1/events":                                 {get},
		station + "/state":                           {get},
		station + "/variables":                       {get},
		transactions:                                 {get},
		transactions + "/{transactionId}":            {get},
	} {
		got := slices.Sorted(maps.Keys(paths[path]))
		if !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", path, got, want)
		}
	}
}

// Every operation of the Command API has a path that ends with the
// name that the spec gives it.
func TestDocument_commands(t *testing.T) {
	t.Parallel()

	const prefix = "/v1/stations/{stationId}/commands/"

	var got []string

	for path, methods := range read(t).Paths {
		name, found := strings.CutPrefix(path, prefix)
		if _, isPost := methods[post]; found && isPost {
			got = append(got, name)
		}
	}

	methods := command.File_ocppapi_command_v1_command_proto.
		Services().ByName("CommandService").Methods()
	want := make([]string, methods.Len())

	for i := range want {
		want[i] = string(methods.Get(i).Name())
	}

	slices.Sort(got)
	slices.Sort(want)

	if !slices.Equal(got, want) {
		t.Errorf("operations = %v, want %v", got, want)
	}
}

// versionsOf returns the first words of the text of a command: the versions
// that have its message.
func versionsOf(request proto.Message) string {
	var versions []string

	for _, version := range []translate.Version{
		translate.OCPP16, translate.OCPP201, translate.OCPP21,
	} {
		_, err := translate.New(version, request)
		if !errors.Is(err, translate.ErrAction) {
			versions = append(versions, string(version))
		}
	}

	switch strings.Join(versions, " ") {
	case "1.6":
		return "OCPP 1.6 only."
	case "2.0.1 2.1":
		return "OCPP 2.0.1 and 2.1."
	case "2.1":
		return "OCPP 2.1 only."
	default:
		return "OCPP 1.6, 2.0.1 and 2.1."
	}
}

// The text of a command names the versions that have its message.
func TestDocument_versions(t *testing.T) {
	t.Parallel()

	texts := map[string]string{}
	for _, operation := range operations(t) {
		texts[operation.ID] = operation.Description
	}

	methods := command.File_ocppapi_command_v1_command_proto.
		Services().ByName("CommandService").Methods()
	for index := range methods.Len() {
		method := methods.Get(index)

		kind, err := protoregistry.GlobalTypes.FindMessageByName(
			method.Input().FullName(),
		)
		if err != nil {
			t.Fatal(err)
		}

		want := "\n\n" + versionsOf(kind.New().Interface())
		if !strings.Contains(texts[string(method.Name())], want) {
			t.Errorf("%s: %q, want %q", method.Name(),
				texts[string(method.Name())], want)
		}
	}
}

// operations returns every operation of the document.
func operations(t *testing.T) []operation {
	t.Helper()

	var result []operation

	for _, methods := range read(t).Paths {
		result = slices.AppendSeq(result, maps.Values(methods))
	}

	return result
}

// A generated client names its functions after the operation ids, so no two
// operations share one. The id is the name of the MCP tool. A stream has no
// tool.
func TestDocument_operationIDs(t *testing.T) {
	t.Parallel()

	const once = 1

	want := map[string]int{
		"Subscribe": once,
	}
	for _, tool := range mcp.Tools() {
		want[tool.Name]++
	}

	got := map[string]int{}
	for _, operation := range operations(t) {
		got[operation.ID]++
	}

	if !maps.Equal(got, want) {
		t.Errorf("ids = %v, want %v", got, want)
	}
}

// Each API is a group of its own, and each operation
// belongs to one of them.
func TestDocument_tags(t *testing.T) {
	t.Parallel()

	want := map[string]bool{}
	for _, tag := range read(t).Tags {
		want[tag["name"]] = true
	}

	got := map[string]bool{}
	for _, operation := range operations(t) {
		got[strings.Join(operation.Tags, " and ")] = true
	}

	if !maps.Equal(got, want) {
		t.Errorf("groups = %v, want %v", got, want)
	}
}

// No path tells the OCPP version: the engine knows it.
func TestDocument_noVersion(t *testing.T) {
	t.Parallel()

	for path := range read(t).Paths {
		if strings.Contains(path, "ocpp") {
			t.Errorf("%s holds a version", path)
		}
	}
}

// Every request needs the API token.
func TestDocument_security(t *testing.T) {
	t.Parallel()

	want := []map[string][]string{{"apiToken": {}}}
	if got := read(t).Security; !reflect.DeepEqual(got, want) {
		t.Errorf("security = %v, want %v", got, want)
	}
}
