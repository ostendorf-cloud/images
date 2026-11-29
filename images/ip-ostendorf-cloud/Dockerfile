# Copyright 2026 Simon Ostendorf
# SPDX-License-Identifier: Apache-2.0

# ip.ostendorf.cloud, ipv4.ostendorf.cloud and ipv6.ostendorf.cloud: the
# client's address as plain text, or as JSON on /json. nginx alone, no
# application: the answer is one variable.
FROM docker.io/nginxinc/nginx-unprivileged:1.30.5-alpine3.24@sha256:56b8272e43a0525f67aed68d1e0794a712d10e3e45a563e118e9a77c817e6f86

LABEL org.opencontainers.image.source="https://github.com/ostendorf-cloud/images" \
      org.opencontainers.image.title="ip-ostendorf-cloud" \
      org.opencontainers.image.description="Shows the client's IP address" \
      org.opencontainers.image.licenses="Apache-2.0"

COPY nginx.conf /etc/nginx/conf.d/default.conf

USER 101
EXPOSE 8080
