#!/usr/bin/env bats
#
# Tests of proto-generate.sh and proto-check.sh. Each test runs in a temporary
# repository. buf and go are fakes on PATH: "buf generate" writes the files of
# ${FILES}, and "buf breaking" exits with the code in ${BREAKS}, if it exists.
# With the category WIRE_JSON, it takes the code in ${WIRE}, and writes its arguments
# to ${WIRE}.args. The code of buf for a breaking change is 100.

setup() {
  export FILES="${BATS_TEST_TMPDIR}/files"
  export BREAKS="${BATS_TEST_TMPDIR}/breaks"
  export WIRE="${BATS_TEST_TMPDIR}/wire"
  FAKEBIN="${BATS_TEST_TMPDIR}/fakebin"
  REPO="${BATS_TEST_TMPDIR}/repo"
  mkdir -p "${FAKEBIN}" "${FILES}/a" "${FILES}/bin/openapi" "${REPO}/openapi"

  cat > "${FAKEBIN}/buf" <<'EOF'
#!/usr/bin/env bash
case "$1" in
  generate) cp -R "${FILES}/." "$3" ;;
  breaking)
    codes="${BREAKS}"
    if [[ "$*" == *WIRE_JSON* ]]; then
      codes="${WIRE}"
      echo "$*" > "${WIRE}.args"
    fi
    [[ ! -e "${codes}" ]] || exit "$(<"${codes}")"
    ;;
esac
EOF
  printf '#!/usr/bin/env bash\ncat\n' > "${FAKEBIN}/go"
  chmod +x "${FAKEBIN}"/*
  PATH="${FAKEBIN}:${PATH}"

  echo 'package a' > "${FILES}/a/a.pb.go"
  printf '/*\nPackage a is a proxy.\n*/\npackage a\n' > "${FILES}/a/a.pb.gw.go"
  echo '{}' > "${FILES}/bin/openapi/ocppapi.swagger.json"

  cp -R "${BATS_TEST_DIRNAME}" "${REPO}/scripts"
  cd "${REPO}"
  git init --quiet
  git config user.name Test
  git config user.email test@example.com
  echo 'bin/' > .gitignore
  mkdir proto
  echo 'syntax = "proto3";' > proto/a.proto
  bash scripts/proto-generate.sh
  commit 'feat: first'
  BASE="$(git rev-parse HEAD)"
}

commit() {
  git add --all
  git commit --quiet --allow-empty -m "$1"
}

@test "generate removes the package comment and the code of a proto that is gone" {
  mkdir old
  touch old/old.pb.go old/old_grpc.pb.go old/old.pb.gw.go old/doc.go
  run bash scripts/proto-generate.sh
  [ "${status}" -eq 0 ]
  [ "$(cat a/a.pb.gw.go)" = "package a" ]
  [ "$(ls old)" = "doc.go" ]
}

@test "generate keeps the code of a dependency" {
  mkdir -p vendor/b
  touch vendor/b/b.pb.go
  run bash scripts/proto-generate.sh
  [ "${status}" -eq 0 ]
  [ -e vendor/b/b.pb.go ]
}

@test "generate works with a temporary folder in the repository" {
  mkdir tmp
  TMPDIR="${PWD}/tmp" run bash scripts/proto-generate.sh
  [ "${status}" -eq 0 ]
  [ -s a/a.pb.go ]
}

@test "generate keeps the files when buf fails" {
  printf '#!/usr/bin/env bash\nexit 1\n' > "${FAKEBIN}/buf"
  run bash scripts/proto-generate.sh
  [ "${status}" -ne 0 ]
  [ -s a/a.pb.go ]
}

@test "check passes with a change that is not committed" {
  echo 'text' > README.md
  run bash scripts/proto-check.sh
  [ "${status}" -eq 0 ]
}

@test "check fails for code that is out of date" {
  echo 'package other' > a/a.pb.go
  run bash scripts/proto-check.sh
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"not up to date"* ]]
}

@test "check fails for the code of a proto that is gone" {
  echo 'package a' > a/old.pb.go
  commit 'feat: old'
  run bash scripts/proto-check.sh
  [ "${status}" -eq 1 ]
}

@test "check fails for a breaking change that no commit declares" {
  echo 100 > "${BREAKS}"
  commit $'feat: more\n\nfix!: is not a subject here'
  run bash scripts/proto-check.sh "${BASE}"
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"no commit declares it"* ]]
}

@test "check passes a breaking change with a mark in the subject" {
  echo 100 > "${BREAKS}"
  commit 'feat(proto)!: less'
  run bash scripts/proto-check.sh "${BASE}"
  [ "${status}" -eq 0 ]
}

@test "check passes a breaking change with a footer" {
  echo 100 > "${BREAKS}"
  commit $'feat: less\n\nBREAKING CHANGE: a is gone.'
  run bash scripts/proto-check.sh "${BASE}"
  [ "${status}" -eq 0 ]
}

@test "check fails when stored messages cannot be read, also for a declared change" {
  mkdir -p proto/a/events/v1 proto/a/data/v1
  echo 'syntax = "proto3";' | tee proto/a/events/v1/e.proto > proto/a/data/v1/d.proto
  commit 'feat: events'
  events="$(git rev-parse HEAD)"
  echo 100 > "${BREAKS}"
  echo 100 > "${WIRE}"
  commit 'feat(proto)!: less'
  run bash scripts/proto-check.sh "${events}"
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"stored or queued"* ]]
  [[ "$(<"${WIRE}.args")" == *"--path proto/a/events/v1"* ]]
  [[ "$(<"${WIRE}.args")" != *"proto/a/data"* ]]
}

@test "check compares stored messages of a file with a new name" {
  mkdir -p proto/a/events/v1
  echo 'syntax = "proto3";' > proto/a/events/v1/e.proto
  commit 'feat: events'
  events="$(git rev-parse HEAD)"
  git mv proto/a/events/v1/e.proto proto/a/events/v1/new.proto
  echo 100 > "${WIRE}"
  commit 'feat(proto)!: new name'
  run bash scripts/proto-check.sh "${events}"
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"stored or queued"* ]]
}

@test "check fails when the stored messages are gone, also for a declared change" {
  mkdir -p proto/a/events/v1
  echo 'syntax = "proto3";' > proto/a/events/v1/e.proto
  commit 'feat: events'
  events="$(git rev-parse HEAD)"
  git rm -q -r proto/a/events
  commit 'feat(proto)!: no events'
  run bash scripts/proto-check.sh "${events}"
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"proto/a/events/v1 is gone"* ]]
}

@test "check fails when buf cannot compare the stored messages" {
  mkdir -p proto/a/events/v1
  echo 'syntax = "proto3";' > proto/a/events/v1/e.proto
  commit 'feat: events'
  events="$(git rev-parse HEAD)"
  echo 1 > "${WIRE}"
  run bash scripts/proto-check.sh "${events}"
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"could not compare"* ]]
}

@test "check fails when buf cannot compare, also for a declared change" {
  echo 1 > "${BREAKS}"
  commit 'feat(proto)!: less'
  run bash scripts/proto-check.sh "${BASE}"
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"could not compare"* ]]
}

@test "check fails for a base that does not exist" {
  run bash scripts/proto-check.sh no-such-ref
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"no commit no-such-ref"* ]]
}

@test "check skips the comparison for a base without protos" {
  echo 100 > "${BREAKS}"
  empty="$(git commit-tree -m empty "$(git hash-object -t tree /dev/null)")"
  run bash scripts/proto-check.sh "${empty}"
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"has no .proto files"* ]]
}

@test "check passes without a breaking change" {
  run bash scripts/proto-check.sh "${BASE}"
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"No breaking change"* ]]
}

@test "check skips the comparison for a base with only the settings of a linter" {
  echo 100 > "${BREAKS}"
  git rm --quiet proto/a.proto
  mkdir -p proto
  echo 'lint:' > proto/.protolint.yaml
  commit 'chore: only settings'
  settings="$(git rev-parse HEAD)"
  git checkout --quiet "${BASE}"
  run bash scripts/proto-check.sh "${settings}"
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"has no .proto files"* ]]
}
