#!/bin/sh
# Copyright 2026 Simon Ostendorf
# SPDX-License-Identifier: Apache-2.0
#
# Rebrands an upstream Excalidraw source tree before it is built, and checks the
# built output afterwards. Every step fails loudly when upstream moved what it
# looks for, so a change upstream stops the build instead of leaving the old
# name in the image.
#
#   rebrand.sh patch <source root> <brand dir>
#   rebrand.sh verify <build output dir> <brand dir>
#
# NAME is the product name, SHORT_NAME the installed app's name.
set -eu

: "${NAME:?NAME must be set}"
: "${SHORT_NAME:?SHORT_NAME must be set}"

fail() {
  echo "rebrand: $*" >&2
  exit 1
}

# Both values are written into TypeScript, HTML and sed expressions without
# escaping, so only letters, digits, dot, space and hyphen are allowed. The C
# locale keeps the bracket expression to ASCII.
LC_ALL=C
export LC_ALL
check_chars() {
  case "$2" in
    *[!A-Za-z0-9.\ -]*) fail "$1 may only contain letters, digits, dot, space and hyphen: '$2'" ;;
  esac
}
check_chars NAME "$NAME"
check_chars SHORT_NAME "$SHORT_NAME"

# The dot is the only character in NAME that a pattern reads specially.
name_pattern="$(printf '%s' "$NAME" | sed 's/\./\\./g')"

# edit <file> <sed arguments...>: in place without sed -i, which differs between
# GNU, BusyBox and BSD sed.
edit() {
  file="$1"
  shift
  sed "$@" "$file" >"$file.rebrand"
  mv "$file.rebrand" "$file"
}

patch() {
  src="$1"
  brand="$2"
  logo="$src/packages/excalidraw/components/ExcalidrawLogo.tsx"
  welcome="$src/packages/excalidraw/components/welcome-screen"
  index="$src/excalidraw-app/index.html"
  config="$src/excalidraw-app/vite.config.mts"
  # The Vite config sets publicDir to "../public", the repository root's public
  # directory. The build copies it as is into excalidraw-app/build.
  public="$src/public"

  for file in "$logo" "$index" "$config" "$public/favicon.ico"; do
    [ -f "$file" ] || fail "upstream no longer has $file"
  done
  grep -Eq 'publicDir: *"\.\./public"' "$config" ||
    fail "$config no longer takes its public files from ../public"
  grep -Eq 'export (const|function) ExcalidrawLogo' "$logo" ||
    fail "$logo no longer exports ExcalidrawLogo"
  grep -rq 'ExcalidrawLogo' "$welcome" ||
    fail "the welcome screen no longer renders ExcalidrawLogo, so the name would stay"

  # The logo component: own icon and name, same exports.
  sed "s|__PRODUCT_NAME__|$NAME|g" "$brand/ExcalidrawLogo.tsx" >"$logo"
  cp "$brand/icon.svg" "$src/packages/excalidraw/components/draw-logo.svg"
  grep -q "\"$name_pattern\"" "$logo" || fail "the product name did not reach the logo component"

  # Page title and the title meta tags. Upstream's formatter puts a long tag on
  # several lines, so the file is read as one line and an attribute may sit
  # anywhere in its tag. Every one of the five must exist and carry the name.
  # Each -e is its own argument, because BSD sed wants a newline after a label.
  edit "$index" \
    -e ':a' -e 'N' -e '$!ba' \
    -e "s|<title>[^<]*</title>|<title>$NAME</title>|" \
    -e "s|\(name=\"title\"[^>]*content=\"\)[^\"]*|\1$NAME|" \
    -e "s|\(property=\"og:site_name\"[^>]*content=\"\)[^\"]*|\1$NAME|" \
    -e "s|\(property=\"og:title\"[^>]*content=\"\)[^\"]*|\1$NAME|" \
    -e "s|\(property=\"twitter:title\"[^>]*content=\"\)[^\"]*|\1$NAME|"
  flat="$(tr '\n' ' ' <"$index")"
  printf '%s' "$flat" | grep -q "<title>$name_pattern</title>" || fail "$index has no title to rename"
  for tag in 'name="title"' 'property="og:site_name"' 'property="og:title"' 'property="twitter:title"'; do
    printf '%s' "$flat" | grep -Eq "${tag}[^>]*content=\"$name_pattern\"" ||
      fail "$index has no $tag tag to rename"
  done

  # The PWA manifest is generated from the Vite config. short_name first, so the
  # second pattern cannot match inside it.
  edit "$config" \
    -e "s|short_name: *\"[^\"]*\"|short_name: \"$SHORT_NAME\"|" \
    -e "s|\([^_a-z]\)name: *\"Excalidraw\"|\1name: \"$NAME\"|"
  grep -Eq "short_name: *\"$SHORT_NAME\"" "$config" || fail "$config has no short_name to rename"
  grep -Eq "[^_a-z]name: *\"$name_pattern\"" "$config" || fail "$config has no name to rename"

  # Favicon, touch and manifest icons. Each one replaces a file upstream ships,
  # and must differ from it.
  set -- "$brand"/icons/*
  [ -f "$1" ] || fail "no icons in $brand/icons"
  for icon in "$@"; do
    target="$public/$(basename "$icon")"
    [ -f "$target" ] || fail "upstream no longer has $target"
    cmp -s "$icon" "$target" && fail "$target is the same as the icon from $brand/icons"
    cp "$icon" "$target"
  done
  # The files the page head and the manifest name must be among them.
  for name in favicon.ico favicon-16x16.png favicon-32x32.png apple-touch-icon.png android-chrome-192x192.png; do
    [ -f "$brand/icons/$name" ] || fail "$brand/icons has no $name"
  done
}

verify() {
  out="$1"
  brand="$2"
  grep -q "<title>$name_pattern</title>" "$out/index.html" || fail "built index.html has the wrong title"
  # The public files are copied into the output as they are, so every built icon
  # must equal the branded one. Upstream's icons would fail here.
  set -- "$brand"/icons/*
  [ -f "$1" ] || fail "no icons in $brand/icons"
  for icon in "$@"; do
    built="$out/$(basename "$icon")"
    [ -f "$built" ] || fail "built output has no $(basename "$icon")"
    cmp -s "$icon" "$built" || fail "$built is not the icon from $brand/icons"
  done
  # The logo component is part of the minified bundle. A match in a source map
  # would not prove that, so only the .js files count.
  found=0
  for js in "$out"/assets/*.js; do
    if [ -f "$js" ] && grep -qF -- "$NAME" "$js"; then
      found=1
      break
    fi
  done
  [ "$found" -eq 1 ] || fail "no bundle in $out/assets carries the name $NAME"
  manifest=""
  for candidate in "$out/manifest.webmanifest" "$out/manifest.json"; do
    [ -f "$candidate" ] && manifest="$candidate"
  done
  [ -n "$manifest" ] || fail "no PWA manifest in $out"
  grep -Eq "\"name\" *: *\"$name_pattern\"" "$manifest" || fail "$manifest does not carry the name $NAME"
  grep -Eq "\"short_name\" *: *\"$SHORT_NAME\"" "$manifest" || fail "$manifest does not carry the short name $SHORT_NAME"
}

case "${1:-}" in
  patch)
    [ "$#" -eq 3 ] || fail "usage: rebrand.sh patch <source root> <brand dir>"
    patch "$2" "$3"
    ;;
  verify)
    [ "$#" -eq 3 ] || fail "usage: rebrand.sh verify <build output dir> <brand dir>"
    verify "$2" "$3"
    ;;
  *) fail "usage: rebrand.sh patch|verify ..." ;;
esac
