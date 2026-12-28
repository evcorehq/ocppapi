# apisite

```sh
go install github.com/evcorehq/ocppapi/internal/apisite@latest
```

Command apisite writes the website that documents the APIs of this module: the
REST API, the gRPC APIs, the queue between the gateway and the core, and the MCP
tools.

```text
apisite IMAGE DIRECTORY
```

IMAGE is the file that "buf build" writes. It holds the protos with their
comments. The command writes the site into DIRECTORY. "make site" runs it.

Every page comes from the protos or from a document that "make proto" generates,
so the site cannot differ from the APIs.

This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
