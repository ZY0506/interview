# ==============================================================
# Stage 1: Build the client binary
# ==============================================================
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /bin/client ./cmd/client

# ==============================================================
# Stage 2: Minimal runtime image
# ==============================================================
FROM gcr.io/distroless/base-debian12:nonroot

COPY --from=builder /bin/client /client

USER nonroot:nonroot

ENTRYPOINT ["/client"]
