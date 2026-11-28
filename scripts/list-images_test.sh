#!/usr/bin/env bash
# Copyright 2026 Simon Ostendorf
# SPDX-License-Identifier: Apache-2.0
#
# Unit tests for list-images.sh. Each case builds a small images/ tree in a temporary
# directory and points the script at it. They run offline and touch nothing else.
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
script="${script_dir}/list-images.sh"
# An explicit template, because macOS mktemp ignores TMPDIR without one.
work="$(mktemp -d "${TMPDIR:-/tmp}/list-images.XXXXXXXX")"
trap 'rm -rf "${work}"' EXIT

failures=0

fail() {
  echo "FAIL: $1" >&2
  failures=$((failures + 1))
}

# make_image <root> <name> creates root/images/name/Dockerfile.
make_image() {
  mkdir -p "$1/images/$2"
  : >"$1/images/$2/Dockerfile"
}

# expect_output <case> <expected> <root> [args] runs the script and compares its output.
expect_output() {
  local name="$1" expected="$2" root="$3" actual
  shift 3
  if ! actual="$(IMAGES_ROOT="${root}" "${script}" "$@" 2>&1)"; then
    fail "${name}: exited non zero with: ${actual}"
    return
  fi
  [ "${actual}" = "${expected}" ] || fail "${name}: expected ${expected}, got ${actual}"
}

# expect_failure <case> <message fragment> <root> [args] requires a non zero exit.
expect_failure() {
  local name="$1" fragment="$2" root="$3" actual
  shift 3
  if actual="$(IMAGES_ROOT="${root}" "${script}" "$@" 2>&1)"; then
    fail "${name}: expected a failure, got ${actual}"
    return
  fi
  [[ "${actual}" == *"${fragment}"* ]] || fail "${name}: expected message containing ${fragment}, got ${actual}"
}

empty="${work}/empty"
mkdir -p "${empty}"
expect_output "lists nothing without an images directory" '[]' "${empty}"

some="${work}/some"
make_image "${some}" kubectl
make_image "${some}" 404-ostendorf-cloud
make_image "${some}" ip-ostendorf-cloud
mkdir -p "${some}/images/not-an-image"
expect_output "lists images sorted and skips a directory without a Dockerfile" \
  '["404-ostendorf-cloud","ip-ostendorf-cloud","kubectl"]' "${some}"

expect_output "selects the image a release tag names" '["kubectl"]' "${some}" kubectl/v1.2.3
expect_output "selects an image whose name starts with a digit" '["404-ostendorf-cloud"]' \
  "${some}" 404-ostendorf-cloud/v0.1.0-rc.1
expect_failure "rejects a tag naming a missing image" "names no image" "${some}" draw/v1.0.0
expect_failure "rejects a tag naming a directory without a Dockerfile" "names no image" "${some}" not-an-image/v1.0.0
expect_failure "rejects a plain version tag" "does not look like" "${some}" v1.0.0
expect_failure "rejects a tag selecting from an empty tree" "names no image" "${empty}" kubectl/v1.0.0
expect_failure "rejects two arguments" "usage" "${some}" kubectl/v1.0.0 extra
expect_failure "rejects a tag with a second version segment" "does not look like" "${some}" kubectl/v1/vlatest
expect_failure "rejects a tag with build metadata" "does not look like" "${some}" kubectl/v1+build
expect_failure "rejects a tag with build metadata after a full version" "does not look like" "${some}" kubectl/v1.2.3+build
expect_failure "rejects a tag with only a major version" "does not look like" "${some}" kubectl/v1
expect_failure "rejects a tag with trailing text" "does not look like" "${some}" kubectl/v1.2.3/extra
expect_failure "rejects a tag with a leading prefix" "does not look like" "${some}" refs/tags/kubectl/v1.2.3

expect_output "prints the version of a release tag" '1.2.3' "${some}" --version kubectl/v1.2.3
expect_output "prints the version with its pre-release suffix" '0.1.0-rc.1' "${some}" \
  --version 404-ostendorf-cloud/v0.1.0-rc.1
expect_failure "rejects a version request for a malformed tag" "does not look like" "${some}" --version kubectl/v1+build
expect_failure "rejects a version request for a missing image" "names no image" "${some}" --version draw/v1.0.0
expect_failure "rejects a version request without a tag" "usage" "${some}" --version
expect_failure "rejects a version request with two tags" "usage" "${some}" --version kubectl/v1.0.0 extra

bad="${work}/bad"
make_image "${bad}" Bad_Name
expect_failure "rejects an image directory name ghcr would refuse" "must match" "${bad}"

if [ "${failures}" -gt 0 ]; then
  echo "${failures} case(s) failed" >&2
  exit 1
fi
echo "list-images: all cases passed"
