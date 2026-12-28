//go:build !functional && !integration

package types_test

import (
	"fmt"

	"github.com/evcorehq/ocppapi/ocpp16/types"
)

// The enum values have the name of the enum in front. The zero value of each
// enum is UNSPECIFIED: on an optional field it means "not sent".
func Example_enum() {
	info := new(types.IdTagInfo)
	fmt.Println(info.GetStatus())

	info.Status = types.
		AuthorizationStatus_AUTHORIZATION_STATUS_CONCURRENT_TX
	fmt.Println(info.GetStatus())
	// Output:
	// AUTHORIZATION_STATUS_UNSPECIFIED
	// AUTHORIZATION_STATUS_CONCURRENT_TX
}
