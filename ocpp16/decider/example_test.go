//go:build !functional && !integration

package decider_test

import (
	"fmt"
	"strings"

	"github.com/evcorehq/ocppapi/ocpp16/decider"
	"github.com/evcorehq/ocppapi/ocpp16/types"
)

// A CSMS answers Authorize.req (OCPP 1.6, section 4.1) in its
// DeciderServiceServer: Accepted for an idTag it knows, Invalid for any
// other. It registers the server with decider.RegisterDeciderServiceServer
// and embeds decider.UnimplementedDeciderServiceServer for the operations it
// does not answer; the engine then sends the spec fallback for those.
func Example_authorize() {
	// An idTag has no upper and lower case (section 7.28).
	known := map[string]bool{"04A2B3C4": true}

	type (
		request  = decider.AuthorizeRequest
		response = decider.AuthorizeResponse
	)

	authorize := func(req *request) *response {
		status := types.AuthorizationStatus_AUTHORIZATION_STATUS_INVALID
		if known[strings.ToUpper(req.GetIdTag())] {
			status = types.AuthorizationStatus_AUTHORIZATION_STATUS_ACCEPTED
		}

		return &response{
			IdTagInfo: &types.IdTagInfo{
				ExpiryDate:  nil,
				ParentIdTag: nil,
				Status:      status,
			},
		}
	}

	for _, idTag := range []string{"04A2B3C4", "04a2b3c4", "FFFFFFFF"} {
		answer := authorize(&request{StationId: "CP001", IdTag: idTag})

		fmt.Println(idTag, answer.GetIdTagInfo().GetStatus())
	}
	// Output:
	// 04A2B3C4 AUTHORIZATION_STATUS_ACCEPTED
	// 04a2b3c4 AUTHORIZATION_STATUS_ACCEPTED
	// FFFFFFFF AUTHORIZATION_STATUS_INVALID
}
