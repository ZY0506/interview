# ==============================================================
# Stage 1: Build the server binary
# ==============================================================
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /src
COPY go.mod ./
RUN go mod download 2>/dev/null || true

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /bin/server ./cmd/server && \
    chmod 555 /bin/server

# ==============================================================
# Stage 2: Minimal runtime image (distroless, non-root)
# ==============================================================
FROM gcr.io/distroless/base-debian12:nonroot

COPY --from=builder --chown=nonroot:nonroot /bin/server /server
COPY --from=builder --chown=nonroot:nonroot /src/rules/fingerprints.json /rules/fingerprints.json

USER nonroot:nonroot

EXPOSE 8080

HEALTHCHECK --interval=5s --timeout=3s --start-period=5s --retries=3 \
    CMD ["/server", "-healthcheck"]

ENTRYPOINT ["/server"]
