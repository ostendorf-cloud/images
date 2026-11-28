#!/usr/bin/env bash
# Copyright 2026 Simon Ostendorf
# SPDX-License-Identifier: Apache-2.0
#
# Prints the images of this repository as a JSON array of names, for a workflow matrix.
# An image is a directory images/<name>/ that holds a Dockerfile. Nothing is listed by hand,
# so a new image directory joins every build and publish matrix without a workflow change.
#
# Usage:
#   list-images.sh              every image, sorted by name
#   list-images.sh <release tag> only the image the tag names, for example kubectl/v1.2.3
#
# The release tag form fails when the tag names no image, so a publish never builds nothing
# and reports success. IMAGES_ROOT overrides the repository root, for the tests.
set -euo pipefail

if [ "$#" -gt 1 ]; then
  echo "usage: list-images.sh [release tag]" >&2
  exit 2
fi

root="${IMAGES_ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)}"
# The name becomes part of a ghcr path, an artifact name and a release tag prefix.
name_pattern='^[a-z0-9][a-z0-9-]*$'

names=()
for dockerfile in "${root}"/images/*/Dockerfile; do
  [ -f "${dockerfile}" ] || continue
  name="$(basename "$(dirname "${dockerfile}")")"
  if ! [[ "${name}" =~ ${name_pattern} ]]; then
    echo "image directory ${name} must match ${name_pattern}" >&2
    exit 1
  fi
  names+=("${name}")
done

if [ "$#" -eq 1 ]; then
  tag="$1"
  if ! [[ "${tag}" =~ ^([a-z0-9][a-z0-9-]*)/v[0-9] ]]; then
    echo "release tag ${tag} does not look like <image>/v<version>" >&2
    exit 1
  fi
  wanted="${BASH_REMATCH[1]}"
  found=0
  if [ "${#names[@]}" -gt 0 ]; then
    for name in "${names[@]}"; do
      [ "${name}" = "${wanted}" ] && found=1
    done
  fi
  if [ "${found}" -eq 0 ]; then
    echo "release tag ${tag} names no image: images/${wanted}/Dockerfile does not exist" >&2
    exit 1
  fi
  names=("${wanted}")
fi

printf '['
separator=''
if [ "${#names[@]}" -gt 0 ]; then
  for name in "${names[@]}"; do
    printf '%s"%s"' "${separator}" "${name}"
    separator=','
  done
fi
printf ']\n'
