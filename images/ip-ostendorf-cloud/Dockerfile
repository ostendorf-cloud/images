# Copyright 2026 Simon Ostendorf
# SPDX-License-Identifier: Apache-2.0

# ip.ostendorf.cloud, ipv4.ostendorf.cloud and ipv6.ostendorf.cloud: the
# client's address as plain text, or as JSON on /json. nginx alone, no
# application: the answer is one variable.
FROM docker.io/nginxinc/nginx-unprivileged:1.31.7-alpine3.24@sha256:b5047b9b76845eac124358373c6852377c52e4b05834a47647e955dd91cb8f1e

LABEL org.opencontainers.image.source="https://github.com/ostendorf-cloud/images" \
      org.opencontainers.image.title="ip-ostendorf-cloud" \
      org.opencontainers.image.description="Shows the client's IP address" \
      org.opencontainers.image.licenses="Apache-2.0"

COPY nginx.conf /etc/nginx/conf.d/default.conf

USER 101
EXPOSE 8080
