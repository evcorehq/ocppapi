# admin

```go
import "github.com/evcorehq/ocppapi/admin"
```

Package admin is the Administration API of the evcore OCPP engine. It manages
the charging stations that may connect, the security profile of each, and what a
station authenticates with: a password, or the subject of its certificate. It
does not depend on an OCPP version.

```text
CreateStation          add a station, so that it may connect
GetStation             read one station
ListStations           read the stations, in pages
SetSecurityProfile     change the security profile by hand
SetAuthorizationKey    change the password by hand
SetCertificateSubject  change what the station certificate must hold
DeleteStation          remove a station, keep an anonymous history
```

[OperatorServiceServer] manages the operators, the companies that run the
stations. A station id is unique for one operator:

```text
CreateOperator         add an operator, and make its API token
GetOperator            read one operator
ListOperators          read the operators, in pages
RenameOperator         change the name; the slug stays
SetOperatorDecider     change the address of the Decider
ReplaceOperatorToken   make a new API token
DeleteOperator         remove an operator without stations
```

The package reference also explains:

- [Passwords](https://pkg.go.dev/github.com/evcorehq/ocppapi/admin#hdr-Passwords)
- [Certificates](https://pkg.go.dev/github.com/evcorehq/ocppapi/admin#hdr-Certificates)
- [Errors](https://pkg.go.dev/github.com/evcorehq/ocppapi/admin#hdr-Errors)
- [REST](https://pkg.go.dev/github.com/evcorehq/ocppapi/admin#hdr-REST)

## Example

An operator adds a station over REST, and asks for one that does not exist.

```go
package main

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
func main() {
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
}
```

Output:

```text
200 true
404 false
```

## Reference

| Name | What it is |
| --- | --- |
| [`RegisterAdministrationServiceHandler`](https://pkg.go.dev/github.com/evcorehq/ocppapi/admin#RegisterAdministrationServiceHandler) | RegisterAdministrationServiceHandler registers the http handlers for service AdministrationService to "mux". |
| [`RegisterAdministrationServiceHandlerClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/admin#RegisterAdministrationServiceHandlerClient) | RegisterAdministrationServiceHandlerClient registers the http handlers for service AdministrationService to "mux". |
| [`RegisterAdministrationServiceHandlerFromEndpoint`](https://pkg.go.dev/github.com/evcorehq/ocppapi/admin#RegisterAdministrationServiceHandlerFromEndpoint) | RegisterAdministrationServiceHandlerFromEndpoint is same as RegisterAdministrationServiceHandler but automatically dials to "endpoint" and closes the connection when "ctx" gets done. |
| [`RegisterAdministrationServiceHandlerServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/admin#RegisterAdministrationServiceHandlerServer) | RegisterAdministrationServiceHandlerServer registers the http handlers for service AdministrationService to "mux". |
| [`RegisterOperatorServiceHandler`](https://pkg.go.dev/github.com/evcorehq/ocppapi/admin#RegisterOperatorServiceHandler) | RegisterOperatorServiceHandler registers the http handlers for service OperatorService to "mux". |
| [`RegisterOperatorServiceHandlerClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/admin#RegisterOperatorServiceHandlerClient) | RegisterOperatorServiceHandlerClient registers the http handlers for service OperatorService to "mux". |
| [`RegisterOperatorServiceHandlerFromEndpoint`](https://pkg.go.dev/github.com/evcorehq/ocppapi/admin#RegisterOperatorServiceHandlerFromEndpoint) | RegisterOperatorServiceHandlerFromEndpoint is same as RegisterOperatorServiceHandler but automatically dials to "endpoint" and closes the connection when "ctx" gets done. |
| [`RegisterOperatorServiceHandlerServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/admin#RegisterOperatorServiceHandlerServer) | RegisterOperatorServiceHandlerServer registers the http handlers for service OperatorService to "mux". |
| [`AdministrationServiceClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/admin#AdministrationServiceClient) | AdministrationServiceClient is the client API for AdministrationService service. |
| [`AdministrationServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/admin#AdministrationServiceServer) | AdministrationServiceServer is the server API for AdministrationService service. |
| [`OperatorServiceClient`](https://pkg.go.dev/github.com/evcorehq/ocppapi/admin#OperatorServiceClient) | OperatorServiceClient is the client API for OperatorService service. |
| [`OperatorServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/admin#OperatorServiceServer) | OperatorServiceServer is the server API for OperatorService service. |
| [`UnsafeAdministrationServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/admin#UnsafeAdministrationServiceServer) | UnsafeAdministrationServiceServer may be embedded to opt out of forward compatibility for this service. |
| [`UnsafeOperatorServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocppapi/admin#UnsafeOperatorServiceServer) | UnsafeOperatorServiceServer may be embedded to opt out of forward compatibility for this service. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/admin).
This package is part of [`ocppapi`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[OperatorServiceServer]: https://pkg.go.dev/github.com/evcorehq/ocppapi/admin#OperatorServiceServer
