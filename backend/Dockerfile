FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

# Build API
FROM builder AS api-builder
RUN go build -o /api ./cmd/api
RUN go install github.com/pressly/goose/v3/cmd/goose@v3.20.0

# Build Worker
FROM builder AS worker-builder
RUN go build -o /worker ./cmd/worker

# API Image
FROM alpine:latest AS api
WORKDIR /app
COPY --from=api-builder /api /app/api
COPY --from=api-builder /go/bin/goose /usr/local/bin/goose
RUN apk add --no-cache curl
COPY migrations /app/migrations
CMD ["/app/api"]

# Worker Image
FROM alpine:latest AS worker
WORKDIR /app
RUN apk add --no-cache tzdata
COPY --from=worker-builder /worker /app/worker
CMD ["/app/worker"]
