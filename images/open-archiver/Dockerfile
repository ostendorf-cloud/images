# syntax=docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183

# Copyright 2026 Simon Ostendorf
# SPDX-License-Identifier: Apache-2.0

# Open Archiver, built from source (github.com/LogicLabs-OU/OpenArchiver).
#
# Upstream's image runs as root and runs `pnpm install --prod` against npm on
# every start. This one installs and builds everything here, runs as node
# (1000:1000), never reaches npm at runtime and has no npm, pnpm or yarn left
# in it. docker-entrypoint.sh replaces `pnpm db:migrate` and
# `pnpm docker-start:oss`.

# Digest from `crane digest docker.io/library/node:22-alpine3.24`, which prints
# the manifest list digest of a multi platform tag.
ARG NODE_IMAGE=docker.io/library/node:22-alpine3.24@sha256:0a7108bf6c7bf5de370ffb1a3ed6be93d405b43ff159f681a8d18c0e2bc2e402

# Upstream release and the commit its tag points at (a lightweight tag):
# `git ls-remote --tags https://github.com/LogicLabs-OU/OpenArchiver.git <tag>`.
# The build fails when they disagree.
ARG OPEN_ARCHIVER_VERSION=v0.6.0
ARG OPEN_ARCHIVER_COMMIT=704a586ff9c1b99dc00d96c11b4219297a96d664

# Upstream pins pnpm 10.13.1, which has published advisories, fixed in 10.34.5.
# packageManager and engines.pnpm are rewritten to this version, the lockfile
# is not touched apart from the integrity below.
ARG PNPM_VERSION=10.34.6

# pnpm refuses a lockfile tarball entry without integrity since 10.34.1, and
# upstream's lockfile has none for SheetJS' xlsx from its own CDN. Pinned here,
# checked by pnpm on download:
# curl -sSfL "$XLSX_TARBALL" | openssl dgst -sha512 -binary | openssl base64 -A
ARG XLSX_TARBALL=https://cdn.sheetjs.com/xlsx-0.20.3/xlsx-0.20.3.tgz
ARG XLSX_INTEGRITY=sha512-oLDq3jw7AcLqKWH2AhCpVTZl8mf6X2YReP+Neh0SJUzV/BdZYjth94tG5toiMB1PPrYtxOCfaoUCkvtuH+3AJA==

# --- source: the tagged commit, verified, with the two patches ---------------
FROM --platform=$BUILDPLATFORM ${NODE_IMAGE} AS source

# The commit check below pins the source. A pinned apk version would break the
# build whenever Alpine drops that git build from its index.
# hadolint ignore=DL3018
RUN apk add --no-cache git

ARG OPEN_ARCHIVER_VERSION
ARG OPEN_ARCHIVER_COMMIT
ARG PNPM_VERSION
ARG XLSX_TARBALL
ARG XLSX_INTEGRITY

WORKDIR /src
RUN set -eu; \
    case "$OPEN_ARCHIVER_COMMIT" in \
      *[!0-9a-f]* | '') echo "OPEN_ARCHIVER_COMMIT is not a commit sha: '$OPEN_ARCHIVER_COMMIT'" >&2; exit 1 ;; \
    esac; \
    [ "${#OPEN_ARCHIVER_COMMIT}" -eq 40 ] || { echo "OPEN_ARCHIVER_COMMIT must be the full 40 character sha" >&2; exit 1; }; \
    git -c advice.detachedHead=false clone --depth 1 --branch "$OPEN_ARCHIVER_VERSION" \
      https://github.com/LogicLabs-OU/OpenArchiver.git .; \
    commit="$(git rev-parse HEAD)"; \
    if [ "$commit" != "$OPEN_ARCHIVER_COMMIT" ]; then \
      echo "$OPEN_ARCHIVER_VERSION is commit $commit, OPEN_ARCHIVER_COMMIT says $OPEN_ARCHIVER_COMMIT" >&2; \
      exit 1; \
    fi; \
    rm -rf .git

# The build fails when an upstream change moves what a patch looks for.
RUN set -eu; \
    entry="resolution: {tarball: $XLSX_TARBALL}"; \
    if [ "$(grep -cF "$entry" pnpm-lock.yaml)" != 1 ]; then \
      echo "pnpm-lock.yaml has no single '$entry' to add the integrity to" >&2; \
      exit 1; \
    fi; \
    sed -i "s|resolution: {tarball: $XLSX_TARBALL}|resolution: {integrity: $XLSX_INTEGRITY, tarball: $XLSX_TARBALL}|" pnpm-lock.yaml; \
    grep -qF "resolution: {integrity: $XLSX_INTEGRITY, tarball: $XLSX_TARBALL}" pnpm-lock.yaml; \
    node -e ' \
      const fs = require("fs"); \
      const p = JSON.parse(fs.readFileSync("package.json", "utf8")); \
      if (!p.packageManager || !p.engines || !p.engines.pnpm) throw new Error("package.json has no packageManager or engines.pnpm to rewrite"); \
      p.packageManager = "pnpm@" + process.env.PNPM_VERSION; \
      p.engines.pnpm = process.env.PNPM_VERSION; \
      fs.writeFileSync("package.json", JSON.stringify(p, null, "\t") + "\n");'

# --- build: every dependency, then upstream's `pnpm build:oss` ---------------
# The output is JavaScript, so it is built once on the build platform.
FROM --platform=$BUILDPLATFORM ${NODE_IMAGE} AS build

ARG PNPM_VERSION
RUN --mount=type=cache,id=open-archiver-npm,target=/root/.npm,sharing=locked \
    npm install -g --no-audit --no-fund "pnpm@${PNPM_VERSION}"

WORKDIR /app
COPY --from=source /src/ ./

# The same install as upstream's build stage.
RUN --mount=type=cache,id=open-archiver-pnpm,target=/pnpm/store,sharing=locked \
    pnpm install --frozen-lockfile --shamefully-hoist --prod=false --store-dir=/pnpm/store

RUN pnpm build:oss

# --- deps: production dependencies for the target platform --------------------
# What upstream's entrypoint installs on every start, here once. It runs on the
# target platform so pnpm picks the matching platform packages. Scripts are
# skipped: upstream allows only esbuild's (drizzle-kit, not used at runtime),
# and the frontend's `prepare` would only write .svelte-kit.
FROM ${NODE_IMAGE} AS deps

ARG PNPM_VERSION
RUN --mount=type=cache,id=open-archiver-npm,target=/root/.npm,sharing=locked \
    npm install -g --no-audit --no-fund "pnpm@${PNPM_VERSION}"

WORKDIR /app
COPY --from=source /src/package.json /src/pnpm-workspace.yaml /src/pnpm-lock.yaml ./
COPY --from=source /src/apps/open-archiver/package.json ./apps/open-archiver/
COPY --from=source /src/packages/backend/package.json ./packages/backend/
COPY --from=source /src/packages/frontend/package.json ./packages/frontend/
COPY --from=source /src/packages/types/package.json ./packages/types/

RUN --mount=type=cache,id=open-archiver-pnpm,target=/pnpm/store,sharing=locked \
    pnpm install --frozen-lockfile --prod --ignore-scripts --store-dir=/pnpm/store

# --- runtime -------------------------------------------------------------------
FROM ${NODE_IMAGE}

ARG OPEN_ARCHIVER_VERSION
ARG OPEN_ARCHIVER_COMMIT

# version and revision are upstream's. The image's own version comes from the
# release tag.
LABEL org.opencontainers.image.source="https://github.com/ostendorf-cloud/images" \
      org.opencontainers.image.title="open-archiver" \
      org.opencontainers.image.description="Open Archiver ${OPEN_ARCHIVER_VERSION} built from source, non root, no npm at runtime" \
      org.opencontainers.image.version="${OPEN_ARCHIVER_VERSION}" \
      org.opencontainers.image.revision="${OPEN_ARCHIVER_COMMIT}" \
      org.opencontainers.image.licenses="Apache-2.0"

# No package manager at runtime. STORAGE_LOCAL_ROOT_PATH is normally an
# emptyDir; the directory keeps the image usable without one.
RUN set -eu; \
    [ "$(id -u node):$(id -g node)" = "1000:1000" ]; \
    rm -rf /usr/local/lib/node_modules/npm /usr/local/lib/node_modules/corepack /opt/yarn-*; \
    rm -f /usr/local/bin/npm /usr/local/bin/npx /usr/local/bin/corepack /usr/local/bin/yarn /usr/local/bin/yarnpkg; \
    mkdir -p /var/data/open-archiver; \
    chown 1000:1000 /var/data/open-archiver

# PORT is the frontend's (SvelteKit adapter-node), PORT_BACKEND the API's,
# which the frontend proxies /api/* to. HOME is the writable /tmp.
ENV NODE_ENV=production \
    HOME=/tmp \
    PORT=3000 \
    PORT_BACKEND=4000 \
    STORAGE_LOCAL_ROOT_PATH=/var/data/open-archiver

WORKDIR /app

# Owned by root and read only for the node user. The paths are upstream's
# production stage; node_modules symlinks the workspace packages below.
COPY --from=deps /app/ ./
COPY --from=build /app/packages/types/dist ./packages/types/dist
COPY --from=build /app/packages/backend/dist ./packages/backend/dist
COPY --from=build /app/packages/backend/src/database/migrations ./packages/backend/src/database/migrations
COPY --from=build /app/packages/frontend/build ./packages/frontend/build
COPY --from=build /app/apps/open-archiver/dist ./apps/open-archiver/dist
COPY --chmod=0755 docker-entrypoint.sh /usr/local/bin/open-archiver-entrypoint

USER 1000:1000
EXPOSE 3000

ENTRYPOINT ["/usr/local/bin/open-archiver-entrypoint"]
