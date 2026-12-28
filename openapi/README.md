# openapi

```go
import "github.com/evcorehq/ocppapi/openapi"
```

Package openapi holds the OpenAPI document of the REST API that the engine
serves: the Administration API and the APIs of each OCPP version. The document
is OpenAPI 3.1, in JSON. "make proto" generates it from the protos and from the
paths in proto/http.yaml, so it cannot differ from the gRPC API.

The id of an operation is the name of its MCP tool, for example GetStation or
ocpp16_Reset. Each API of each OCPP version has its own tag, for example "OCPP
1.6 Command".

<https://evcorehq.github.io/ocppapi/rest.html> shows the document.

## Example

Read the document. To serve it, write Document() as the body of an HTTP response
with the content type application/json.

```go
var document struct {
    OpenAPI string         `json:"openapi"`
    Paths   map[string]any `json:"paths"`
}

err := json.Unmarshal(openapi.Document(), &document)
if err != nil {
    fmt.Println(err)

    return
}

_, hasStations := document.Paths["/v1/stations"]
fmt.Println("OpenAPI", document.OpenAPI, hasStations)
```

Output:

```text
OpenAPI 3.1.1 true
```

## Reference

| Name | What it is |
| --- | --- |
| [`Document`](https://pkg.go.dev/github.com/evcorehq/ocppapi/openapi#Document) | Document returns the OpenAPI document. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/openapi).
This package is part of [`ocppapi`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
