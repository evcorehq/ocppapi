#!/usr/bin/env bash
# Generates the Go code and the API documents from the protos under proto/, and
# removes the Go code of a proto that is gone.
#
# protoc-gen-grpc-gateway writes a package comment in each *.pb.gw.go file.
# pkg.go.dev would show it next to the one of doc.go, so this script removes
# it.
#
# buf and the protoc plugins must be on PATH. make proto installs them at the
# pinned versions and runs this script.
set -euo pipefail

out="$(mktemp -d)"
trap 'rm -rf "${out}"' EXIT

# A failure keeps the files that exist.
buf generate -o "${out}"

while IFS= read -r file; do
  sed -i.bak '/^\/\*$/,/^\*\/$/d' "${file}"
  rm "${file}.bak"
done < <(find "${out}" -name '*.pb.gw.go')

find . \( -name '*.pb.go' -o -name '*.pb.gw.go' \) -not -path './bin/*' -delete
cp -R "${out}/." .

# Write the document in one step, so a failure keeps the one that exists.
go run ./internal/openapi31 \
  <bin/openapi/ocppapi.swagger.json >bin/openapi/ocppapi.json
mv bin/openapi/ocppapi.json openapi/ocppapi.json
