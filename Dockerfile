# ==============================================================================
# Build Stage
# ==============================================================================
FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/korpdb-api ./cmd/api

# ==============================================================================
# Final Stage (< 20MB)
# ==============================================================================
FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/korpdb-api .
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

USER nobody:nobody

ENTRYPOINT ["/app/korpdb-api"]
