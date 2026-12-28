#!/usr/bin/env bash
# Generates the Go code and the API documents from the protos under proto/.
#
# protoc-gen-grpc-gateway writes a package comment in each *.pb.gw.go file.
# pkg.go.dev would show it next to the one of doc.go, so this script removes
# it.
#
# buf and the protoc plugins must be on PATH. make proto installs them at the
# pinned versions and runs this script.
set -euo pipefail

buf generate

while IFS= read -r file; do
  sed -i.bak '/^\/\*$/,/^\*\/$/d' "${file}"
  rm "${file}.bak"
done < <(find . -name '*.pb.gw.go' -not -path './bin/*')

# Write the document in one step, so a failure keeps the one that exists.
go run ./internal/openapi31 \
  <bin/openapi/ocppapi.swagger.json >bin/openapi/ocppapi.json
mv bin/openapi/ocppapi.json openapi/ocppapi.json
