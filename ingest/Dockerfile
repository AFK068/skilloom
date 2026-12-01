# Stage 1: Build
FROM golang:1.26-alpine AS builder

# Set working directory for the build
WORKDIR /src

# Copy dependency files first to cache Go modules
COPY go.mod go.sum ./

# Download Go dependencies
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build a static, stripped binary
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ingest ./cmd/ingest

# Stage 2: Run
FROM gcr.io/distroless/static-debian12:nonroot

# Set working directory for runtime
WORKDIR /app

# Copy compiled binary from build stage
COPY --from=builder /out/ingest /app/ingest

# Copy default config file required at startup
COPY --from=builder /src/config.yaml /app/config.yaml

# Run Gin in production mode (no debug logs)
ENV GIN_MODE=release

# Start the ingest service
ENTRYPOINT ["/app/ingest"]
