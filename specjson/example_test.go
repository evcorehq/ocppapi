//go:build !functional && !integration

package specjson_test

import (
	"errors"
	"fmt"

	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/specjson"
)

// The JSON has the names and the values of the spec.
func ExampleMarshal() {
	request := new(command.ResetRequest)
	request.StationId = "CS001"
	request.Type = command.ResetEnumType_RESET_ENUM_TYPE_ON_IDLE

	text, err := specjson.Marshal(request)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(text))
	// Output:
	// {"stationId":"CS001","type":"OnIdle"}
}

// The error names the field that breaks the spec.
func ExampleUnmarshal() {
	request := new(command.ResetRequest)

	err := specjson.Unmarshal(
		[]byte(`{"stationId":"CS001","type":"Restart"}`), request,
	)

	refused, ok := errors.AsType[*specjson.Error](err)
	if ok {
		fmt.Println(refused.Field)
	}
	// Output:
	// type
}
