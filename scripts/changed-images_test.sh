#!/usr/bin/env bash
# Copyright 2026 Simon Ostendorf
# SPDX-License-Identifier: Apache-2.0
#
# Unit tests for changed-images.sh. Each case builds a small git repository in a temporary
# directory, makes a branch with one kind of change and points the script at it. They run
# offline and touch nothing else.
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
script="${script_dir}/changed-images.sh"
# An explicit template, because macOS mktemp ignores TMPDIR without one.
work="$(mktemp -d "${TMPDIR:-/tmp}/changed-images.XXXXXXXX")"
trap 'rm -rf "${work}"' EXIT

# The test repositories ignore the configuration of whoever runs the test.
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null
export GIT_AUTHOR_NAME=test GIT_AUTHOR_EMAIL=test@example.invalid
export GIT_COMMITTER_NAME=test GIT_COMMITTER_EMAIL=test@example.invalid

failures=0

fail() {
  echo "FAIL: $1" >&2
  failures=$((failures + 1))
}

# git_in <repo> <args> runs git quietly in a test repository.
git_in() {
  local repo="$1"
  shift
  git -C "${repo}" "$@" >/dev/null
}

# write_file <repo> <path> [content] creates or replaces a file, with its directories.
write_file() {
  mkdir -p "$(dirname "$1/$2")"
  printf '%s\n' "${3:-content}" >"$1/$2"
}

# commit_all <repo> <message> commits every change in the work tree.
commit_all() {
  git_in "$1" add -A
  git_in "$1" commit -q -m "$2"
}

# new_repo <name> creates work/name on main with the images a, b and kube, a directory
# images/docs without a Dockerfile, the shared files and a README, then branches to pr.
new_repo() {
  local repo="${work}/$1"
  mkdir -p "${repo}"
  git_in "${repo}" init -q -b main
  local image
  for image in a b kube kubectl; do
    write_file "${repo}" "images/${image}/Dockerfile" "FROM scratch"
    write_file "${repo}" "images/${image}/src/app.txt"
  done
  write_file "${repo}" images/docs/notes.md
  write_file "${repo}" .github/workflows/checks.yaml
  write_file "${repo}" .github/workflows/publish.yaml
  write_file "${repo}" scripts/list-images.sh
  write_file "${repo}" README.md
  commit_all "${repo}" "base"
  git_in "${repo}" checkout -q -b pr
  echo "${repo}"
}

# expect_output <case> <expected> <repo> [args] runs the script and compares its output.
expect_output() {
  local name="$1" expected="$2" repo="$3" actual
  shift 3
  if ! actual="$(IMAGES_ROOT="${repo}" "${script}" "$@" 2>&1)"; then
    fail "${name}: exited non zero with: ${actual}"
    return
  fi
  [ "${actual}" = "${expected}" ] || fail "${name}: expected ${expected}, got ${actual}"
}

# expect_failure <case> <message fragment> <repo> [args] requires a non zero exit.
expect_failure() {
  local name="$1" fragment="$2" repo="$3" actual
  shift 3
  if actual="$(IMAGES_ROOT="${repo}" "${script}" "$@" 2>&1)"; then
    fail "${name}: expected a failure, got ${actual}"
    return
  fi
  [[ "${actual}" == *"${fragment}"* ]] || fail "${name}: expected message containing ${fragment}, got ${actual}"
}

all='["a","b","kube","kubectl"]'

repo="$(new_repo push)"
expect_output "lists every image without a base ref" "${all}" "${repo}"

repo="$(new_repo one)"
write_file "${repo}" images/a/src/app.txt changed
commit_all "${repo}" "change a"
expect_output "lists the one image that changed" '["a"]' "${repo}" main

repo="$(new_repo two)"
write_file "${repo}" images/a/src/app.txt changed
write_file "${repo}" images/kube/Dockerfile "FROM scratch # changed"
commit_all "${repo}" "change a and kube"
expect_output "lists two changed images sorted" '["a","kube"]' "${repo}" main

repo="$(new_repo prefix)"
write_file "${repo}" images/kubectl/src/app.txt changed
commit_all "${repo}" "change kubectl"
expect_output "does not select an image whose name is a prefix of the changed one" '["kubectl"]' "${repo}" main

repo="$(new_repo several)"
write_file "${repo}" images/a/src/one.txt
commit_all "${repo}" "first commit"
write_file "${repo}" images/b/src/two.txt
commit_all "${repo}" "second commit"
expect_output "collects changes over several commits" '["a","b"]' "${repo}" main

repo="$(new_repo none)"
expect_output "lists nothing for a branch without changes" '[]' "${repo}" main

repo="$(new_repo outside)"
write_file "${repo}" README.md changed
write_file "${repo}" .github/workflows/publish.yaml changed
write_file "${repo}" images/docs/notes.md changed
commit_all "${repo}" "change files that build nothing"
expect_output "lists nothing for files outside images and the shared paths, or a directory without a Dockerfile" \
  '[]' "${repo}" main

repo="$(new_repo workflow)"
write_file "${repo}" .github/workflows/checks.yaml changed
commit_all "${repo}" "change checks.yaml"
expect_output "lists every image when checks.yaml changed" "${all}" "${repo}" main

repo="$(new_repo script)"
write_file "${repo}" scripts/new-helper.sh
commit_all "${repo}" "add a script"
expect_output "lists every image when a script was added" "${all}" "${repo}" main

repo="$(new_repo moved)"
git_in "${repo}" mv scripts/list-images.sh README-moved.sh
commit_all "${repo}" "move a script out of scripts"
expect_output "lists every image when a file moved out of scripts" "${all}" "${repo}" main

repo="$(new_repo added)"
write_file "${repo}" images/new/Dockerfile "FROM scratch"
commit_all "${repo}" "add an image"
expect_output "lists a new image" '["new"]' "${repo}" main

repo="$(new_repo deleted)"
git_in "${repo}" rm -r -q images/b
commit_all "${repo}" "delete b"
expect_output "never lists a deleted image" '[]' "${repo}" main

repo="$(new_repo deleted-and-changed)"
git_in "${repo}" rm -r -q images/b
write_file "${repo}" images/a/src/app.txt changed
commit_all "${repo}" "delete b and change a"
expect_output "lists the changed image but not the deleted one" '["a"]' "${repo}" main

repo="$(new_repo deleted-with-shared)"
git_in "${repo}" rm -r -q images/b
write_file "${repo}" scripts/list-images.sh changed
commit_all "${repo}" "delete b and change a script"
expect_output "lists only the remaining images when a shared file changed and one image is gone" \
  '["a","kube","kubectl"]' "${repo}" main

repo="$(new_repo dockerfile-removed)"
git_in "${repo}" rm -q images/b/Dockerfile
commit_all "${repo}" "remove the Dockerfile of b"
expect_output "never lists an image whose Dockerfile is gone" '[]' "${repo}" main

repo="$(new_repo moved-base)"
git_in "${repo}" checkout -q main
write_file "${repo}" images/b/src/app.txt "landed on main"
write_file "${repo}" scripts/list-images.sh "landed on main"
commit_all "${repo}" "main moves on"
git_in "${repo}" checkout -q pr
write_file "${repo}" images/a/src/app.txt changed
commit_all "${repo}" "change a"
expect_output "ignores what landed on the base branch after the branch point" '["a"]' "${repo}" main

repo="$(new_repo remote-base)"
git_in "${repo}" update-ref refs/remotes/origin/main main
write_file "${repo}" images/kube/src/app.txt changed
commit_all "${repo}" "change kube"
expect_output "accepts a remote tracking ref as the base" '["kube"]' "${repo}" origin/main

repo="$(new_repo failures)"
expect_failure "rejects a base ref that does not exist" "does not resolve" "${repo}" origin/missing
expect_failure "rejects two arguments" "usage" "${repo}" main extra

shallow_origin="$(new_repo shallow-origin)"
write_file "${shallow_origin}" images/a/src/app.txt changed
commit_all "${shallow_origin}" "change a"
git_in "${shallow_origin}" checkout -q main
write_file "${shallow_origin}" images/b/src/app.txt changed
commit_all "${shallow_origin}" "change b on main"
git_in "${shallow_origin}" checkout -q pr
shallow="${work}/shallow"
git_in "${work}" clone -q --depth 1 --no-single-branch "file://${shallow_origin}" "${shallow}"
git_in "${shallow}" checkout -q pr
expect_failure "fails instead of printing nothing when the merge base is missing" "no merge base" "${shallow}" origin/main

empty="${work}/empty"
mkdir -p "${empty}"
git_in "${empty}" init -q -b main
git_in "${empty}" commit -q --allow-empty -m "empty"
expect_output "lists nothing for a repository without images" '[]' "${empty}"
expect_output "lists nothing for a repository without images and no change" '[]' "${empty}" main

if [ "${failures}" -gt 0 ]; then
  echo "${failures} case(s) failed" >&2
  exit 1
fi
echo "changed-images: all cases passed"
