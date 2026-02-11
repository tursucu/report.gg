FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy workspace definition
COPY go.work go.work.sum ./
COPY pkg ./pkg
COPY services/core-api ./services/core-api
COPY services/worker ./services/worker

# Build
RUN go build -o worker ./services/worker/main.go

# Runnable image
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/worker .
CMD ["./worker"]
