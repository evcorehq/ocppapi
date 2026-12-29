#!/usr/bin/env bash
# Checks the protos under proto/:
#
#   1. buf lint passes.
#   2. The committed code is what proto-generate.sh writes.
#   3. buf breaking finds no breaking change against a base git ref, given as
#      the first argument. With no argument, or a base that has no protos
#      yet, this check is skipped. A change that declares itself breaking in
#      a commit message, as "type!:" or with a "BREAKING CHANGE:" footer,
#      passes with a notice, as in the API diff of the CI workflow.
#
# buf and the protoc plugins must be on PATH. make proto-check
# installs them at the pinned versions and runs this script.
set -euo pipefail

base="${1:-}"

if [[ -z "$(find proto -name '*.proto' -print -quit 2>/dev/null)" ]]; then
  echo "No .proto files under proto/: nothing to check."
  exit 0
fi

buf lint

bash "$(dirname "$0")/proto-generate.sh"
changes="$(git status --porcelain)"
if [[ -n "${changes}" ]]; then
  echo "::error::The generated code is not up to date. Run make proto and commit the result."
  echo "${changes}"
  git --no-pager diff
  exit 1
fi
echo "The generated code is up to date."

if [[ -z "${base}" ]]; then
  echo "No base ref: skipping buf breaking."
  exit 0
fi

if ! git ls-tree -r --name-only "${base}" -- proto | grep -q '\.proto$'; then
  echo "The base ${base} has no .proto files: skipping buf breaking."
  exit 0
fi

if buf breaking --against ".git#ref=${base}"; then
  echo "No breaking change against ${base}."
  exit 0
fi

messages="$(git log --format='%B' "${base}..HEAD")"
if grep -qE '^([a-z]+(\([^)]*\))?!|BREAKING CHANGE): ' <<<"${messages}"; then
  echo "::notice::Breaking changes of the protos against ${base}, declared as breaking."
  exit 0
fi

echo "::error::The protos break against ${base}, and no commit declares it."
exit 1
