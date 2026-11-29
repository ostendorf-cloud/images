#!/usr/bin/env bash
# Copyright 2026 Simon Ostendorf
# SPDX-License-Identifier: Apache-2.0
#
# Prints the images a change touches as a JSON array of names, for a workflow matrix. The array
# has the same shape as list-images.sh, which defines what an image is.
#
# Usage:
#   changed-images.sh              every image, for a push to the default branch
#   changed-images.sh <base ref>   only the images changed between the merge base of <base ref>
#                                  and HEAD, for a pull request
#
# An image counts as changed when a file under images/<name>/ differs. A change to a shared file,
# .github/workflows/checks.yaml or anything under scripts/, can alter every build, so it selects
# every image. A deleted image is never listed, because list-images.sh reads the checked out tree.
# The script fails when the base ref or the merge base is missing, so a shallow checkout can never
# turn into an empty matrix that reports success. IMAGES_ROOT overrides the repository root,
# which must be the top level of the git work tree, for the tests.
set -euo pipefail

usage() {
  echo "usage: changed-images.sh [base ref]" >&2
  exit 2
}

[ "$#" -le 1 ] || usage

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export IMAGES_ROOT="${IMAGES_ROOT:-$(cd "${script_dir}/.." && pwd)}"
root="${IMAGES_ROOT}"
# Paths that can change the build of every image, as git pathspecs relative to the root.
shared_paths=(.github/workflows/checks.yaml scripts)

all="$("${script_dir}/list-images.sh")"

if [ "$#" -eq 0 ]; then
  echo "${all}"
  exit 0
fi

base="$1"
if ! git -C "${root}" rev-parse --verify --quiet "${base}^{commit}" >/dev/null; then
  echo "base ref ${base} does not resolve to a commit, fetch it or check out with full history" >&2
  exit 1
fi

# changed_files <pathspec> prints the changed paths below it. The base...HEAD form diffs against
# the merge base, so commits that landed on the base branch after the branch point do not count.
# --no-renames lists both sides of a move, so a file moved out of a shared path still counts.
changed_files() {
  git -C "${root}" diff --name-only --no-renames "${base}...HEAD" -- "$@"
}

# Assignments, not tests, so a git failure stops the script instead of reading as no change.
shared_changed="$(changed_files "${shared_paths[@]}")"

# Names match list-images.sh's name pattern, so the JSON needs no escaping.
names=()
list="${all#\[}"
list="${list%\]}"
list="${list//\"/}"
if [ -n "${list}" ]; then
  IFS=',' read -r -a names <<<"${list}"
fi

printf '['
separator=''
if [ "${#names[@]}" -gt 0 ]; then
  for name in "${names[@]}"; do
    if [ -z "${shared_changed}" ]; then
      image_changed="$(changed_files "images/${name}/")"
      [ -n "${image_changed}" ] || continue
    fi
    printf '%s"%s"' "${separator}" "${name}"
    separator=','
  done
fi
printf ']\n'
