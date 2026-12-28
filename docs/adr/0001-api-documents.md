# 0001. One document and one website for each API, generated from the protos

- Status: Accepted
- Date: 2026-12-28

## Context

The protos are the source of every API of the engine. A developer who does not
use Go or gRPC needs the APIs in a standard format, and a page to read them.

The OpenAPI document was OpenAPI 2.0. The three OCPP versions shared operation
ids, such as `CommandService_Reset`, which OpenAPI forbids, and they shared
tags. The gateway contract had no document except its proto.

## Decision

`make proto` generates each document from the protos, and CI checks that the
committed files are current.

| API | Document |
| --- | --- |
| REST | OpenAPI 3.1 |
| Gateway contract | AsyncAPI 3.1 |
| gRPC | The protos |
| MCP | Tool definitions |

- **OpenAPI 3.1, not 3.2.** Version 3.2 describes streams better, but
  openapi-generator 7.29.0 refuses it, and a CSMS developer may use that tool.
  The version is one constant in `internal/openapi31`.
- **A converter of our own.** `protoc-gen-openapiv3` of grpc-gateway v2.35.0
  writes OpenAPI 3.1, but its output is alpha and it does not read
  `proto/http.yaml`. `internal/openapi31` converts the output of
  `protoc-gen-openapiv2`, which is stable, with the standard library only.
- **The website is in this repository**, next to the protos. `make site` writes
  it with Go templates, so it needs no Node.js.
  [Scalar](https://github.com/scalar/scalar) shows the OpenAPI document. The
  site serves its own copy, so a visitor makes no request to another server.

## Consequences

- A change of a proto changes the documents and the website in the same pull
  request.
- The website follows `main`. An engine serves the OpenAPI document of its own
  version at `/openapi.json`.
- When openapi-generator reads OpenAPI 3.2, the change to 3.2 is small.
