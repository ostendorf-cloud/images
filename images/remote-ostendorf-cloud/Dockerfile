# Copyright 2026 Simon Ostendorf
# SPDX-License-Identifier: Apache-2.0

FROM docker.io/nginxinc/nginx-unprivileged:1.30.5-alpine3.24@sha256:56b8272e43a0525f67aed68d1e0794a712d10e3e45a563e118e9a77c817e6f86

LABEL org.opencontainers.image.source="https://github.com/ostendorf-cloud/images" \
      org.opencontainers.image.title="remote-ostendorf-cloud" \
      org.opencontainers.image.description="Static support page for RustDesk at remote.ostendorf.cloud" \
      org.opencontainers.image.licenses="Apache-2.0"

COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY index.html script.js stylesheet.css favicon.svg image_0.png image_1.png image_2.png /usr/share/nginx/html/

USER 101
EXPOSE 8080
