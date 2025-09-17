# Stage 1: Build the Go application
FROM golang:1.25.1-alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum files to take advantage of Docker's layer caching
COPY go.mod .

RUN go mod tidy

# Copy the rest of the source code
COPY . .

# Download dependencies
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the binary
# CGO_ENABLED=0 is important for creating a statically linked binary
# This means the final binary has no dependencies on the host system's C libraries,
# making the final image very portable and small.
RUN CGO_ENABLED=0 go build -o /go-web-app

# Stage 2: Create the final lightweight image
FROM alpine:latest

# Set a non-root user for security best practices
RUN adduser -D -g '' appuser
USER appuser

# Expose the port the application listens on
EXPOSE 8080

# Copy the binary from the builder stage
COPY --from=builder /go-web-app /go-web-app

# Set the command to run the application
CMD ["/go-web-app"]