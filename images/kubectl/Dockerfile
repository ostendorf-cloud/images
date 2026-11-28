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
FROM registry.k8s.io/kubectl:v1.37.0@sha256:5ed410ebac5dc976cc717098994dcdb29bbbd38f6bd65f582311f5be4ba719cf AS kubectl

FROM docker.io/library/alpine:3.24@sha256:294b683cb724975bec92580e1e685676bd4b50bda910ddb8c51d4cabeaec77e6

LABEL org.opencontainers.image.source="https://github.com/ostendorf-cloud/images" \
      org.opencontainers.image.title="kubectl" \
      org.opencontainers.image.description="kubectl with a shell, for in cluster Jobs" \
      org.opencontainers.image.licenses="Apache-2.0"

COPY --from=kubectl /bin/kubectl /usr/local/bin/kubectl

# nobody. Nothing here writes, and the Jobs that use it mount their own tmp.
USER 65534:65534

ENTRYPOINT ["/usr/local/bin/kubectl"]
