FROM golang:1.25-bookworm

ARG TARGETARCH

# Install system dependencies
RUN apt-get update && apt-get install -y --no-install-recommends \
    git \
    curl \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

# Install golangci-lint
RUN curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b /usr/local/bin v2.11.4

# Install goreleaser (multi-arch)
RUN ARCH=$(echo ${TARGETARCH} | sed 's/amd64/x86_64/;s/arm64/arm64/') && \
    curl -sSfL "https://github.com/goreleaser/goreleaser/releases/download/v2.6.1/goreleaser_Linux_${ARCH}.tar.gz" | tar -xz -C /usr/local/bin goreleaser

# Install cosign (multi-arch)
RUN curl -sSfL "https://github.com/sigstore/cosign/releases/download/v2.4.1/cosign-linux-${TARGETARCH}" -o /usr/local/bin/cosign \
    && chmod +x /usr/local/bin/cosign

# Install govulncheck
RUN go install golang.org/x/vuln/cmd/govulncheck@latest

WORKDIR /workspace
