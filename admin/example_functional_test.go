//go:build !unit && !integration

package admin_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/evcorehq/ocppapi/admin"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// engine stands in for the engine, which serves the API.
type engine struct {
	admin.UnimplementedAdministrationServiceServer
}

// CreateStation answers with the station and a password for it.
func (engine) CreateStation(
	_ context.Context,
	request *admin.CreateStationRequest,
) (*admin.CreateStationResponse, error) {
	return &admin.CreateStationResponse{
		Station: &admin.Station{
			StationId:           request.GetStationId(),
			SecurityProfile:     request.GetSecurityProfile(),
			HasAuthorizationKey: true,
			Subprotocol:         "",
			Connected:           false,
			CertificateSubject:  request.GetCertificateSubject(),
		},
		AuthorizationKey:  new("6B7341394D6E326250715234745536775638785A"),
		BasicAuthPassword: new("ksA9Mn2bPqR4tU6wV8xZ"),
	}, nil
}

// GetStation knows no station.
func (engine) GetStation(
	_ context.Context,
	request *admin.GetStationRequest,
) (*admin.GetStationResponse, error) {
	return nil, status.Errorf(
		codes.NotFound, "no station %q", request.GetStationId(),
	)
}

// An operator adds a station over REST, and asks for one that does not exist.
func Example_rest() {
	mux := runtime.NewServeMux()

	err := admin.RegisterAdministrationServiceHandlerServer(
		context.Background(), mux, new(engine),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	create := httptest.NewRequestWithContext(
		context.Background(), http.MethodPost, "/v1/stations",
		strings.NewReader(`{"stationId": "CP001", "securityProfile": 1}`),
	)
	get := httptest.NewRequestWithContext(
		context.Background(), http.MethodGet, "/v1/stations/CP404",
		http.NoBody,
	)

	for _, request := range []*http.Request{create, get} {
		answer := httptest.NewRecorder()
		mux.ServeHTTP(answer, request)

		body, err := io.ReadAll(answer.Body)
		if err != nil {
			fmt.Println(err)

			return
		}

		fmt.Println(answer.Code, strings.Contains(
			string(body), "authorizationKey",
		))
	}
	// Output:
	// 200 true
	// 404 false
}
