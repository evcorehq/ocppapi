# Protos

The protos of `ocppapi`, one directory per proto package:
`proto/ocppapi/<contract>/v<N>/`. The proto package carries the version, so
`buf breaking` can guard it. The Go import path does not: it is
`github.com/evcorehq/ocppapi/<contract>`.

Change a proto, then run `make proto` and commit the proto and the generated
Go code together. CI runs `make proto-check`.
