# protoc-gen-asyncapi

```sh
go install github.com/evcorehq/ocppapi/internal/protoc-gen-asyncapi@latest
```

Command protoc-gen-asyncapi is a protoc plugin that writes the AsyncAPI document
of the gateway contract, as the file ocppapi.json.

The file base.json holds what the proto cannot say: the destinations and the
keys on the queue. The plugin adds the schema of every message of the proto
package ocppapi.gateway.v1, with its comments.

This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
