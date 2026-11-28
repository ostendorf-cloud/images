# Copyright 2026 Simon Ostendorf
# SPDX-License-Identifier: Apache-2.0

# The builder runs on the build host and cross compiles for the target platform.
FROM --platform=$BUILDPLATFORM docker.io/library/golang:1.27.1-alpine3.24@sha256:8a5910f31396cd4d89662f56c68b3ae31d374308270a1c3bd96672ee5ed43414 AS builder

WORKDIR /src
ENV CGO_ENABLED=0

COPY . .

RUN go vet ./... && go test ./...

ARG TARGETOS
ARG TARGETARCH
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/404-ostendorf-cloud .

FROM scratch

LABEL org.opencontainers.image.source="https://github.com/ostendorf-cloud/images" \
      org.opencontainers.image.title="404-ostendorf-cloud" \
      org.opencontainers.image.description="Catch all 404 page with a random landscape photo from Unsplash" \
      org.opencontainers.image.licenses="Apache-2.0"

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /out/404-ostendorf-cloud /404-ostendorf-cloud

USER 65532:65532
EXPOSE 8080

ENTRYPOINT ["/404-ostendorf-cloud"]
