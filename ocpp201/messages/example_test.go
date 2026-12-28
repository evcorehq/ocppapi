//go:build !functional && !integration

package messages_test

import (
	"fmt"

	"github.com/evcorehq/ocppapi/ocpp201/messages"
	"google.golang.org/protobuf/encoding/protojson"
)

// Read a BootNotificationRequest, as it comes over REST or in a stored event.
// The Get methods are safe on a field that the Charging Station did not send.
func Example_bootNotification() {
	request := new(messages.BootNotificationRequest)

	err := protojson.Unmarshal([]byte(`{
		"reason": "BOOT_REASON_ENUM_TYPE_POWER_UP",
		"chargingStation": {"vendorName": "Acme", "model": "One"}
	}`), request)
	if err != nil {
		fmt.Println(err)

		return
	}

	station := request.GetChargingStation()
	fmt.Println(request.GetReason())
	fmt.Println(station.GetVendorName(), station.GetModel())
	fmt.Printf("%q\n", station.GetSerialNumber())
	// Output:
	// BOOT_REASON_ENUM_TYPE_POWER_UP
	// Acme One
	// ""
}
