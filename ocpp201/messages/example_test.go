//go:build !functional && !integration

package messages_test

import (
	"fmt"

	"github.com/evcorehq/ocppapi/ocpp201/messages"
	"github.com/evcorehq/ocppapi/specjson"
)

// Read a BootNotificationRequest from the JSON of the spec, as the REST API
// writes it. The Get methods are safe on a field that the Charging Station did
// not send.
func Example_bootNotification() {
	request := new(messages.BootNotificationRequest)

	err := specjson.Unmarshal([]byte(`{
		"reason": "PowerUp",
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
