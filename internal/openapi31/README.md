# openapi31

```sh
go install github.com/evcorehq/ocppapi/internal/openapi31@latest
```

Command openapi31 reads the OpenAPI 2.0 document that protoc-gen-openapiv2
writes, and writes it as OpenAPI 3.1. "make proto" runs it.

The generator of grpc-gateway for OpenAPI 3.1 is an alpha version, and it does
not read the paths from proto/http.yaml. So this command converts the stable
output. It also corrects what the protos cannot express:

- The operation id is the name of the MCP tool, for example "Reset".
- Each API has its own tag.
- The values are those of the spec: "OnIdle" for an enumeration, a number for a
  decimal, and any JSON value for a CustomDataType.
- The document says that a request needs the API token.
- A field whose comment starts with "Required." is required.

This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
