# GO_VERSION mirrors go.mod's `go` directive (major.minor only).
# `just` exports it from go.mod so docker compose passes it through here.
ARG GO_VERSION=1.25
FROM golang:${GO_VERSION}-bookworm

ARG TARGETARCH

# Install system dependencies
RUN apt-get update && apt-get install -y --no-install-recommends \
    git \
    curl \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

# golangci-lint is pinned via the Go `tool` directive in go.mod; run via
# `go tool golangci-lint`. No standalone install needed in this image.

# Install goreleaser (multi-arch)
RUN ARCH=$(echo ${TARGETARCH} | sed 's/amd64/x86_64/;s/arm64/arm64/') && \
    curl -sSfL "https://github.com/goreleaser/goreleaser/releases/download/v2.6.1/goreleaser_Linux_${ARCH}.tar.gz" | tar -xz -C /usr/local/bin goreleaser

# Install cosign (multi-arch)
RUN curl -sSfL "https://github.com/sigstore/cosign/releases/download/v2.4.1/cosign-linux-${TARGETARCH}" -o /usr/local/bin/cosign \
    && chmod +x /usr/local/bin/cosign

# Install govulncheck
RUN go install golang.org/x/vuln/cmd/govulncheck@latest

WORKDIR /workspace
