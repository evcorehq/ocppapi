#!/usr/bin/env bats
#
# Tests of proto-generate.sh and proto-check.sh. Each test runs in a temporary
# repository. buf and go are fakes on PATH: "buf generate" writes the files of
# ${FILES}, and "buf breaking" fails when ${BREAKS} exists.

setup() {
  export FILES="${BATS_TEST_TMPDIR}/files"
  export BREAKS="${BATS_TEST_TMPDIR}/breaks"
  FAKEBIN="${BATS_TEST_TMPDIR}/fakebin"
  REPO="${BATS_TEST_TMPDIR}/repo"
  mkdir -p "${FAKEBIN}" "${FILES}/a" "${FILES}/bin/openapi" "${REPO}/openapi"

  cat > "${FAKEBIN}/buf" <<'EOF'
#!/usr/bin/env bash
case "$1" in
  generate) cp -R "${FILES}/." "$3" ;;
  breaking) [[ ! -e "${BREAKS}" ]] ;;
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
  echo 'package b' > a/a.pb.go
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
  touch "${BREAKS}"
  commit $'feat: more\n\nfix!: is not a subject here'
  run bash scripts/proto-check.sh "${BASE}"
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"no commit declares it"* ]]
}

@test "check passes a breaking change with a mark in the subject" {
  touch "${BREAKS}"
  commit 'feat(proto)!: less'
  run bash scripts/proto-check.sh "${BASE}"
  [ "${status}" -eq 0 ]
}

@test "check passes a breaking change with a footer" {
  touch "${BREAKS}"
  commit $'feat: less\n\nBREAKING CHANGE: a is gone.'
  run bash scripts/proto-check.sh "${BASE}"
  [ "${status}" -eq 0 ]
}
