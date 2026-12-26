//go:build !functional && !integration

package openapi_test

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocppapi/ocpp16/command"
	"github.com/evcorehq/ocppapi/openapi"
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
	Info  map[string]string         `json:"info"`
	Paths map[string]map[string]any `json:"paths"`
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
		t.Errorf("title = %q", got)
	}
}

// The Administration API has the usual REST methods on a station. The Data
// and Events APIs only read.
func TestDocument_stations(t *testing.T) {
	t.Parallel()

	const (
		chargePoint  = "/v1/stations/{stationId}/ocpp16"
		transactions = chargePoint + "/transactions"
	)

	paths := read(t).Paths

	for path, want := range map[string][]string{
		"/v1/stations":                               {get, post},
		"/v1/stations/{stationId}":                   {del, get},
		"/v1/stations/{stationId}/security-profile":  {put},
		"/v1/stations/{stationId}/authorization-key": {post},
		"/v1/operators":                              {get, post},
		"/v1/operators/{operatorId}":                 {del, get},
		"/v1/operators/{operatorId}/name":            {put},
		"/v1/operators/{operatorId}/decider":         {put},
		"/v1/operators/{operatorId}/token":           {post},
		"/v1/ocpp16/events":                          {get},
		chargePoint:                                  {get},
		transactions:                                 {get},
		transactions + "/{transactionId}":            {get},
	} {
		got := slices.Sorted(maps.Keys(paths[path]))
		if !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", path, got, want)
		}
	}
}

// Every operation of the OCPP 1.6 Command API has a path that ends with the
// name that the spec gives it.
func TestDocument_ocpp16Operations(t *testing.T) {
	t.Parallel()

	const prefix = "/v1/stations/{stationId}/ocpp16/"

	var got []string

	for path, methods := range read(t).Paths {
		name, found := strings.CutPrefix(path, prefix)
		if _, isPost := methods[post]; found && isPost {
			got = append(got, name)
		}
	}

	methods := command.File_ocppapi_ocpp16_command_v1_command_proto.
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
