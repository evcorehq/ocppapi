//go:build !functional && !integration

package ocppapi_test

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocppapi/admin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
)

// A CSMS opens one gRPC connection to the engine and uses every API over it:
// give the connection to the New function of each client. Each call carries the
// API token of the operator in its metadata.
//
//nolint:testableexamples // It needs an engine that runs.
func Example() {
	conn, err := grpc.NewClient(
		"ocpp.example.com:9090",
		grpc.WithTransportCredentials(credentials.NewTLS(nil)),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	defer func() { _ = conn.Close() }()

	ctx := metadata.AppendToOutgoingContext(
		context.Background(), "authorization", "Bearer "+"the API token",
	)

	stations := admin.NewAdministrationServiceClient(conn)

	response, err := stations.GetStation(
		ctx, &admin.GetStationRequest{StationId: "CP001"},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("connected:", response.GetStation().GetConnected())
}
