# Stage 1: Build static Go binary
FROM golang:alpine AS builder

WORKDIR /app

# Download dependencies first so Docker caches layers properly
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server ./cmd/api

# Stage 2: Minimal runtime image
FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=builder /app/server ./server

ENV SERVER_PORT=8080
EXPOSE 8080

CMD ["./server"]