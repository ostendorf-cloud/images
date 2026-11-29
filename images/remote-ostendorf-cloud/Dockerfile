# Copyright 2026 Simon Ostendorf
# SPDX-License-Identifier: Apache-2.0

FROM docker.io/nginxinc/nginx-unprivileged:1.31.7-alpine3.24@sha256:b5047b9b76845eac124358373c6852377c52e4b05834a47647e955dd91cb8f1e

LABEL org.opencontainers.image.source="https://github.com/ostendorf-cloud/images" \
      org.opencontainers.image.title="remote-ostendorf-cloud" \
      org.opencontainers.image.description="Static support page for RustDesk at remote.ostendorf.cloud" \
      org.opencontainers.image.licenses="Apache-2.0"

COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY index.html script.js stylesheet.css favicon.svg image_0.png image_1.png image_2.png /usr/share/nginx/html/

USER 101
EXPOSE 8080
