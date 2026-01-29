# Build stage to get CA certificates
FROM alpine:3.21 AS certs
RUN apk add --no-cache ca-certificates

# Final minimal image
FROM scratch

COPY --from=certs /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY freedomains /freedomains

ENTRYPOINT ["/freedomains"]
