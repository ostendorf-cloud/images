#!/bin/sh
# Rebrands an upstream Excalidraw source tree before it is built, and checks the
# built output afterwards. Every step fails loudly when upstream moved what it
# looks for, so a change upstream stops the build instead of leaving the old
# name in the image.
#
#   rebrand.sh patch <source root> <brand dir>
#   rebrand.sh verify <build output dir>
#
# NAME is the product name, SHORT_NAME the installed app's name.
set -eu

: "${NAME:?NAME must be set}"
: "${SHORT_NAME:?SHORT_NAME must be set}"

fail() {
  echo "rebrand: $*" >&2
  exit 1
}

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
  public="$src/excalidraw-app/public"

  for file in "$logo" "$index" "$config" "$public/favicon.ico"; do
    [ -f "$file" ] || fail "upstream no longer has $file"
  done
  grep -Eq 'export (const|function) ExcalidrawLogo' "$logo" ||
    fail "$logo no longer exports ExcalidrawLogo"
  grep -rq 'ExcalidrawLogo' "$welcome" ||
    fail "the welcome screen no longer renders ExcalidrawLogo, so the name would stay"

  # The logo component: own icon and name, same exports.
  sed "s|__PRODUCT_NAME__|$NAME|g" "$brand/ExcalidrawLogo.tsx" >"$logo"
  cp "$brand/icon.svg" "$src/packages/excalidraw/components/draw-logo.svg"
  grep -q "\"$name_pattern\"" "$logo" || fail "the product name did not reach the logo component"

  # Page title and the title meta tags. A tag upstream does not have is skipped.
  edit "$index" \
    -e "s|<title>[^<]*</title>|<title>$NAME</title>|" \
    -e "s|\(name=\"title\" content=\"\)[^\"]*|\1$NAME|" \
    -e "s|\(property=\"og:site_name\" content=\"\)[^\"]*|\1$NAME|" \
    -e "s|\(property=\"og:title\" content=\"\)[^\"]*|\1$NAME|" \
    -e "s|\(property=\"twitter:title\" content=\"\)[^\"]*|\1$NAME|"
  grep -q "<title>$name_pattern</title>" "$index" || fail "$index has no title to rename"

  # The PWA manifest is generated from the Vite config. short_name first, so the
  # second pattern cannot match inside it.
  edit "$config" \
    -e "s|short_name: *\"[^\"]*\"|short_name: \"$SHORT_NAME\"|" \
    -e "s|\([^_a-z]\)name: *\"Excalidraw\"|\1name: \"$NAME\"|"
  grep -Eq "short_name: *\"$SHORT_NAME\"" "$config" || fail "$config has no short_name to rename"
  grep -Eq "[^_a-z]name: *\"$name_pattern\"" "$config" || fail "$config has no name to rename"

  # Favicon, touch and manifest icons. Each one replaces a file upstream ships.
  for icon in "$brand"/icons/*; do
    cp "$icon" "$public/$(basename "$icon")"
  done
}

verify() {
  out="$1"
  grep -q "<title>$name_pattern</title>" "$out/index.html" || fail "built index.html has the wrong title"
  manifest=""
  for candidate in "$out/manifest.webmanifest" "$out/manifest.json"; do
    [ -f "$candidate" ] && manifest="$candidate"
  done
  [ -n "$manifest" ] || fail "no PWA manifest in $out"
  grep -Eq "\"name\" *: *\"$name_pattern\"" "$manifest" || fail "$manifest does not carry the name $NAME"
  grep -Eq "\"short_name\" *: *\"$SHORT_NAME\"" "$manifest" || fail "$manifest does not carry the short name $SHORT_NAME"
}

case "${1:-}" in
  patch) [ "$#" -eq 3 ] || fail "usage: rebrand.sh patch <source root> <brand dir>"; patch "$2" "$3" ;;
  verify) [ "$#" -eq 2 ] || fail "usage: rebrand.sh verify <build output dir>"; verify "$2" ;;
  *) fail "usage: rebrand.sh patch|verify ..." ;;
esac
