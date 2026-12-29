//go:build !functional && !integration

package specoption_test

import (
	"testing"

	"github.com/evcorehq/ocppapi/internal/specoption"
	types16 "github.com/evcorehq/ocppapi/ocpp16/types"
	types201 "github.com/evcorehq/ocppapi/ocpp201/types"
	types21 "github.com/evcorehq/ocppapi/ocpp21/types"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// The numbers of the first two values of an enumeration.
const (
	unspecified protoreflect.EnumNumber = 0
	first       protoreflect.EnumNumber = 1
)

func TestValue(t *testing.T) {
	t.Parallel()

	for want, enum := range map[string]protoreflect.EnumDescriptor{
		"Accepted":  types16.AuthorizationStatus(0).Descriptor(),
		"Alerting":  types201.EventTriggerEnumType(0).Descriptor(),
		"Immediate": types21.ResetEnumType(0).Descriptor(),
	} {
		_, found := specoption.Value(enum.Values().ByNumber(unspecified))
		if found {
			t.Errorf("%s: UNSPECIFIED has a spec value", enum.FullName())
		}

		got, found := specoption.Value(enum.Values().ByNumber(first))
		if !found || got != want {
			t.Errorf("%s: got %q, want %q", enum.FullName(), got, want)
		}
	}
}

// encodingOf names the encoding of a field.
func encodingOf(
	message protoreflect.ProtoMessage, name protoreflect.Name,
) string {
	field := message.ProtoReflect().Descriptor().Fields().ByName(name)

	switch {
	case specoption.IsDecimal(field):
		return "decimal"
	case specoption.IsJSON(field):
		return "JSON"
	default:
		return "plain"
	}
}

func TestEncoding(t *testing.T) {
	t.Parallel()

	for _, message := range []protoreflect.ProtoMessage{
		new(types16.ChargingSchedule),
		new(types201.ChargingScheduleType),
		new(types21.ChargingScheduleType),
	} {
		if got := encodingOf(message, "min_charging_rate"); got != "decimal" {
			t.Errorf("minChargingRate: %s", got)
		}

		if got := encodingOf(message, "duration"); got != "plain" {
			t.Errorf("duration: %s", got)
		}
	}

	if got := encodingOf(new(types21.EVSEType), "custom_data"); got != "JSON" {
		t.Errorf("customData: %s", got)
	}
}
