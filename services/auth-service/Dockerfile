# Stage 1: Build the go app
FROM golang:alpine AS builder

WORKDIR /app

# Copy the Go module manifests
COPY go.mod go.sum ./

# Download all dependencies. Dependencies will be cached if the go.mod and go.sum files are not changed
RUN go mod download && go mod verify

# Copy the source code
COPY . .

# Build the Go App
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -installsuffix cgo -o main ./cmd

# Stage 2: Run
FROM alpine:latest

# Install necessary libraries
RUN apk --no-cache add tzdata ca-certificates

WORKDIR /app

# Copy the library from the build stage
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/main /app/main

# Expose port (if necessary)
ENTRYPOINT [ "/app/main" ]