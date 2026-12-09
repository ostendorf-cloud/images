# syntax=docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183

# Copyright 2026 Simon Ostendorf
# SPDX-License-Identifier: Apache-2.0

# kubectl with a shell, for the Jobs that apply something to the cluster and
# then check that it arrived: the install-crds chart downloads a bundle, verifies
# its checksum, applies it server side and waits for every CRD to be
# Established.
#
# Upstream's kubectl image is distroless and has no shell, no wget and no
# sha256sum, so the binary is lifted out of it onto Alpine rather than
# downloaded. Both images are multi architecture, so one build serves amd64 and
# arm64 and nothing is fetched at build time.
#
# The kubectl minor version tracks the cluster's: one minor of skew is
# supported, more is not.
FROM registry.k8s.io/kubectl:v1.37.4@sha256:ffa73f706fa1bd37dee6b5300670334b0275a8754ac263f7623b1ff51e219c21 AS kubectl

FROM docker.io/library/alpine:3.25@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc

LABEL org.opencontainers.image.source="https://github.com/ostendorf-cloud/images" \
      org.opencontainers.image.title="kubectl" \
      org.opencontainers.image.description="kubectl with a shell, for in cluster Jobs" \
      org.opencontainers.image.licenses="Apache-2.0"

COPY --from=kubectl /bin/kubectl /usr/local/bin/kubectl

# nobody. Nothing here writes, and the Jobs that use it mount their own tmp.
USER 65534:65534

ENTRYPOINT ["/usr/local/bin/kubectl"]
