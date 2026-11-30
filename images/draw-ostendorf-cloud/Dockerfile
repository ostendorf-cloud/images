# syntax=docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183

# Copyright 2026 Simon Ostendorf
# SPDX-License-Identifier: Apache-2.0

# draw.ostendorf.cloud: upstream Excalidraw, built from its release source with
# the own name and logo. The source is cloned at a tag and checked against its
# commit, rebrand.sh patches it and fails when upstream moved what it looks for,
# then upstream's own docker build runs. nginx-unprivileged serves the result.

# Digests from `crane digest` of each tag, which prints the manifest list
# digest of a multi platform tag.
ARG NODE_IMAGE=docker.io/library/node:22-alpine3.24@sha256:1314fb30ec37592d5845e5a160d522c0e680972aa534549940b8d73bde88481a
ARG NGINX_IMAGE=docker.io/nginxinc/nginx-unprivileged:1.31.7-alpine3.24@sha256:b5047b9b76845eac124358373c6852377c52e4b05834a47647e955dd91cb8f1e

# Upstream release and the commit its tag points at:
# `git ls-remote --tags https://github.com/excalidraw/excalidraw.git <tag>`.
# For an annotated tag, the commit is the line ending in `^{}`.
# The build fails when they disagree or the commit is empty.
ARG EXCALIDRAW_VERSION=v0.18.0
ARG EXCALIDRAW_COMMIT=817d8c553c3389650f8b4503984a6d4a5d2f0c11

# The product name and the name of the installed app.
ARG NAME="draw.ostendorf.cloud"
ARG SHORT_NAME="draw"

# --- source: the tagged commit, verified --------------------------------------
FROM --platform=$BUILDPLATFORM ${NODE_IMAGE} AS source

# The commit check below pins the source. A pinned apk version would break the
# build whenever Alpine drops that git build from its index.
# hadolint ignore=DL3018
RUN apk add --no-cache git

ARG EXCALIDRAW_VERSION
ARG EXCALIDRAW_COMMIT

WORKDIR /src
RUN set -eu; \
    case "$EXCALIDRAW_COMMIT" in \
      *[!0-9a-f]* | '') echo "EXCALIDRAW_COMMIT is not a commit sha: '$EXCALIDRAW_COMMIT'" >&2; exit 1 ;; \
    esac; \
    [ "${#EXCALIDRAW_COMMIT}" -eq 40 ] || { echo "EXCALIDRAW_COMMIT must be the full 40 character sha" >&2; exit 1; }; \
    git -c advice.detachedHead=false clone --depth 1 --branch "$EXCALIDRAW_VERSION" \
      https://github.com/excalidraw/excalidraw.git .; \
    commit="$(git rev-parse HEAD)"; \
    if [ "$commit" != "$EXCALIDRAW_COMMIT" ]; then \
      echo "$EXCALIDRAW_VERSION is commit $commit, EXCALIDRAW_COMMIT says $EXCALIDRAW_COMMIT" >&2; \
      exit 1; \
    fi; \
    rm -rf .git

# --- icons: favicon, touch and manifest icons rendered from icon.svg -----------
# PNG and ICO files are the same on every architecture, so this runs once on the
# build machine's platform.
FROM --platform=$BUILDPLATFORM ${NODE_IMAGE} AS icons

# The base digest pins Alpine and the packages only render the icons. A pinned
# apk version would break the build whenever Alpine drops that build.
# hadolint ignore=DL3018
RUN apk add --no-cache imagemagick imagemagick-svg

WORKDIR /icons
COPY icon.svg .
RUN set -eu; \
    for size in 16 32; do \
      magick -background none -density 384 icon.svg -resize "${size}x${size}" "favicon-${size}x${size}.png"; \
    done; \
    magick -background none -density 384 icon.svg -resize 180x180 apple-touch-icon.png; \
    for size in 192 512; do \
      magick -background none -density 384 icon.svg -resize "${size}x${size}" "android-chrome-${size}x${size}.png"; \
      magick -background none -density 384 icon.svg -resize "${size}x${size}" "maskable_icon_x${size}.png"; \
    done; \
    magick -background none -density 384 icon.svg -define icon:auto-resize=48,32,16 favicon.ico; \
    cp icon.svg favicon.svg; \
    rm icon.svg

# --- build: the rebranded source, upstream's docker build ----------------------
# The output is static files, so it is built once on the build platform.
FROM --platform=$BUILDPLATFORM ${NODE_IMAGE} AS build

ARG NAME
ARG SHORT_NAME

WORKDIR /app
COPY --from=source /src/ ./

COPY rebrand.sh ExcalidrawLogo.tsx icon.svg /brand/
COPY --from=icons /icons/ /brand/icons/
RUN NAME="$NAME" SHORT_NAME="$SHORT_NAME" sh /brand/rebrand.sh patch /app /brand

# The same two steps as upstream's Dockerfile. NODE_ENV=production is set only
# after the install, so the dev dependencies the build needs are there. Optional
# dependencies stay on: rollup and esbuild ship their native binary that way.
RUN --mount=type=cache,id=draw-yarn,target=/usr/local/share/.cache/yarn,sharing=locked \
    yarn install --frozen-lockfile --network-timeout 600000

RUN NODE_ENV=production yarn build:app:docker \
    && NAME="$NAME" SHORT_NAME="$SHORT_NAME" sh /brand/rebrand.sh verify /app/excalidraw-app/build /brand

# --- runtime -------------------------------------------------------------------
FROM ${NGINX_IMAGE}

ARG EXCALIDRAW_VERSION
ARG EXCALIDRAW_COMMIT

# version and revision are upstream's. The image's own version comes from the
# release tag.
LABEL org.opencontainers.image.source="https://github.com/ostendorf-cloud/images" \
      org.opencontainers.image.title="draw-ostendorf-cloud" \
      org.opencontainers.image.description="Excalidraw ${EXCALIDRAW_VERSION} as draw.ostendorf.cloud" \
      org.opencontainers.image.version="${EXCALIDRAW_VERSION}" \
      org.opencontainers.image.revision="${EXCALIDRAW_COMMIT}" \
      org.opencontainers.image.licenses="Apache-2.0 AND MIT"

COPY --from=build /app/excalidraw-app/build /usr/share/nginx/html
# The build output carries upstream's code, so its MIT notice ships with it.
COPY --from=source /src/LICENSE /usr/share/licenses/excalidraw/LICENSE

# The base image already runs as nginx (101) and listens on 8080.
USER 101:101
EXPOSE 8080
