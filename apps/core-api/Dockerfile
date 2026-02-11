FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy go mod/sum files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build
RUN go build -o core-api main.go

# Runner
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/core-api .

EXPOSE 4000
CMD ["./core-api"]
