# ============================
# 1 Build Stage
# ============================
FROM golang:alpine AS builder

# Set working directory inside container
WORKDIR /app

# Copy all project files into container
COPY . .

# Enable Go modules + download dependencies
RUN go mod download

# Build a static binary (no CGO)
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/main.go


# ============================
# 2 Run Stage
# ============================
FROM alpine:latest

# Set working directory
WORKDIR /app

# Copy the built binary from the "builder" stage
COPY --from=builder /app/main .

# Expose port 80 for container communication
EXPOSE 80

# Start the application
CMD ["./main"]
