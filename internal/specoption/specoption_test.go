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
	unspecified = 0
	first       = 1
)

func TestValue(t *testing.T) {
	t.Parallel()

	for want, enum := range map[string]protoreflect.EnumDescriptor{
		"Accepted":  types16.AuthorizationStatus(unspecified).Descriptor(),
		"Alerting":  types201.EventTriggerEnumType(unspecified).Descriptor(),
		"BatteryIn": types21.BatterySwapEventEnumType(unspecified).Descriptor(),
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

// A value outside the spec keeps its proto name.
func TestText(t *testing.T) {
	t.Parallel()

	values := types16.AuthorizationStatus(unspecified).Descriptor().Values()

	for number, want := range map[protoreflect.EnumNumber]string{
		unspecified: "AUTHORIZATION_STATUS_UNSPECIFIED",
		first:       "Accepted",
	} {
		got := specoption.Text(values.ByNumber(number))
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestAsValue(t *testing.T) {
	t.Parallel()

	got := specoption.AsValue("Optional. A CustomDataType, as JSON\ntext.")
	if want := "Optional. A CustomDataType."; got != want {
		t.Errorf("got %q, want %q", got, want)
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
