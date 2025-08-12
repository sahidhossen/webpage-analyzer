# Builder stage
FROM golang:1.24-alpine AS builder

# Install necessary packages for CGO and make
RUN apk add --no-cache gcc musl-dev sqlite-dev make

WORKDIR /app

# Copy Go module files and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code and .env file
COPY . .

# Enable CGO
ENV CGO_ENABLED=1

# Build binary using Makefile
RUN go build -o bin/webpage-analyzer ./cmd/server

# Final stage
FROM alpine:latest

# Install sqlite runtime libraries (optional, good to have)
RUN apk add --no-cache sqlite-libs

# Copy the built binary
COPY --from=builder /app/bin/webpage-analyzer /usr/local/bin/webpage-analyzer

# Set working directory (if your app expects .env in /app)
WORKDIR /app

EXPOSE 8082

ENTRYPOINT ["/usr/local/bin/webpage-analyzer"]
