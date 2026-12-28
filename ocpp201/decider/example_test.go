//go:build !functional && !integration

package decider_test

import (
	"fmt"
	"strings"

	"github.com/evcorehq/ocppapi/ocpp201/decider"
	"github.com/evcorehq/ocppapi/ocpp201/messages"
	"github.com/evcorehq/ocppapi/ocpp201/types"
)

// The answers of the example.
const (
	accepted = types.
			AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_ACCEPTED
	unknown = types.
		AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_UNKNOWN
)

// A CSMS answers an AuthorizeRequest (use case C01) in its
// DeciderServiceServer: Accepted for an idToken it knows, Unknown for any
// other. It registers the server with decider.RegisterDeciderServiceServer and
// embeds decider.UnimplementedDeciderServiceServer for the operations it does
// not answer; the engine then sends the spec fallback for those.
func Example_authorize() {
	// An idToken is not case-sensitive.
	known := map[string]bool{"04A2B3C4": true}

	authorize := func(
		req *decider.AuthorizeRequest,
	) *decider.AuthorizeResponse {
		info := new(types.IdTokenInfoType)
		info.Status = unknown

		if known[strings.ToUpper(req.GetRequest().GetIdToken().GetIdToken())] {
			info.Status = accepted
		}

		response := new(messages.AuthorizeResponse)
		response.IdTokenInfo = info

		return &decider.AuthorizeResponse{Response: response}
	}

	for _, idToken := range []string{"04a2b3c4", "FFFFFFFF"} {
		request := new(messages.AuthorizeRequest)
		request.IdToken = &types.IdTokenType{
			IdToken:        idToken,
			Type:           types.IdTokenEnumType_ID_TOKEN_ENUM_TYPE_ISO14443,
			AdditionalInfo: nil,
			CustomData:     nil,
		}

		answer := authorize(&decider.AuthorizeRequest{
			StationId: "CS001", Request: request,
		})

		fmt.Println(idToken, answer.GetResponse().GetIdTokenInfo().GetStatus())
	}
	// Output:
	// 04a2b3c4 AUTHORIZATION_STATUS_ENUM_TYPE_ACCEPTED
	// FFFFFFFF AUTHORIZATION_STATUS_ENUM_TYPE_UNKNOWN
}
