#!/usr/bin/env bash
# Checks the protos under proto/:
#
#   1. buf lint passes.
#   2. The Go code and the documents are what proto-generate.sh writes. A
#      change that is not committed yet is no error.
#   3. buf breaking finds no breaking change against a base git ref, given as
#      the first argument. With no argument, or a base that has no protos
#      yet, this check is skipped. A base that does not exist is an error. A
#      change that declares itself breaking in a commit message, as "type!:"
#      in the subject or with a "BREAKING CHANGE:" footer, passes with a
#      notice, as in the API diff of the CI workflow.
#   4. buf breaking finds no change of the messages that programs store or
#      queue that makes old bytes unreadable, against the same base. The
#      category WIRE_JSON also sees two fields that exchange their numbers. No
#      commit message can declare such a change: the old bytes stay.
#
# buf and the protoc plugins must be on PATH. make proto-check
# installs them at the pinned versions and runs this script.
set -euo pipefail

base="${1:-}"

index="$(mktemp)"
trap 'rm -f "${index}"' EXIT

# Prints the git tree of all files as they are now, with the changes that are
# not committed.
files_now() {
  cp "$(git rev-parse --git-path index)" "${index}"
  GIT_INDEX_FILE="${index}" git add --all
  GIT_INDEX_FILE="${index}" git write-tree
}

buf lint

before="$(files_now)"
bash "$(dirname "$0")/proto-generate.sh"
after="$(files_now)"
if [[ "${before}" != "${after}" ]]; then
  echo "::error::The generated code is not up to date. Run make proto and commit the result."
  git --no-pager diff "${before}" "${after}"
  exit 1
fi
echo "The generated code is up to date."

if [[ -z "${base}" ]]; then
  echo "No base ref: skipping buf breaking."
  exit 0
fi

if ! git rev-parse --verify --quiet "${base}^{commit}" >/dev/null; then
  echo "::error::There is no commit ${base} to compare the protos with."
  exit 1
fi

files="$(git ls-tree -r --name-only "${base}" -- proto)"
if ! grep -q '\.proto$' <<<"${files}"; then
  echo "The base ${base} has no .proto files: skipping buf breaking."
  exit 0
fi

# Exits when buf failed for another reason than a breaking change. buf exits
# with 100 for a breaking change.
stop_on_failure() {
  if (($1 != 0 && $1 != 100)); then
    echo "::error::buf could not compare the protos with ${base}."
    exit 1
  fi
}

# The events are in the outbox and the webhook queue of a program, with the
# types in them. The gateway queues its frames. The paths are directories, so
# that a file with a new name is compared too.
stored=()
while IFS= read -r directory; do
  if [[ ! "${directory}" =~ /(events|types|messages|gateway)/v1$ ]]; then
    continue
  fi
  if [[ ! -d "${directory}" ]]; then
    echo "::error::${directory} is gone: a program cannot read its stored or queued messages of ${base} any more."
    exit 1
  fi
  stored+=(--path "${directory}")
done < <(grep '\.proto$' <<<"${files}" | sed 's|/[^/]*$||' | sort -u)

if ((${#stored[@]} > 0)); then
  wire='{"version":"v2","modules":[{"path":"proto"}],"breaking":{"use":["WIRE_JSON"]}}'
  status=0
  buf breaking --against ".git#ref=${base}" --config "${wire}" "${stored[@]}" || status=$?
  stop_on_failure "${status}"
  if ((status != 0)); then
    echo "::error::A program cannot read its stored or queued messages of ${base} any more."
    exit 1
  fi
fi

status=0
buf breaking --against ".git#ref=${base}" || status=$?
stop_on_failure "${status}"
if ((status == 0)); then
  echo "No breaking change against ${base}."
  exit 0
fi

subjects="$(git log --format='%s' "${base}..HEAD")"
messages="$(git log --format='%B' "${base}..HEAD")"
if grep -qE '^[a-z]+(\([^)]*\))?!: ' <<<"${subjects}" ||
  grep -q '^BREAKING CHANGE: ' <<<"${messages}"; then
  echo "::notice::Breaking changes of the protos against ${base}, declared as breaking."
  exit 0
fi

echo "::error::The protos break against ${base}, and no commit declares it."
exit 1
