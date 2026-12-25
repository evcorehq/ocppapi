//go:build !functional && !integration

package types_test

import (
	"fmt"

	"github.com/evcorehq/ocppapi/ocpp201/types"
	"google.golang.org/protobuf/proto"
)

// The option spec_value holds the value of the spec.
func Example_specValue() {
	phase := types.PhaseEnumType_PHASE_ENUM_TYPE_L1_N

	value := phase.Descriptor().Values().ByNumber(phase.Number())
	fmt.Println(proto.GetExtension(value.Options(), types.E_SpecValue))
	// Output: L1-N
}
