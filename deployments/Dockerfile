
# ==========================================
# BUILDER
# ==========================================

FROM golang:1.27.3-alpine AS builder

WORKDIR /app

# Dependencies
COPY go.mod go.sum ./

RUN go mod download

# Application source
COPY . .

# Build
RUN CGO_ENABLED=0 go build \
    -trimpath \
    -ldflags="-s -w" \
    -o server ./cmd/api

# ==========================================
# RUNTIME
# ==========================================

FROM alpine:3.22

RUN apk --no-cache add ca-certificates

WORKDIR /app

RUN addgroup -S app && adduser -S -G app app

COPY --from=builder --chown=app:app /app/server .

USER app

EXPOSE 8080

ENTRYPOINT ["./server"]
