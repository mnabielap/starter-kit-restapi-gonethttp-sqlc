# --- Builder Stage ---
FROM golang:1.25.4-alpine AS builder

# Install git and make
RUN apk add --no-cache git make

WORKDIR /app

# Copy go.mod and go.sum first
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/api

# --- Final Stage ---
FROM alpine:latest

WORKDIR /usr/src/app

# Install ca-certificates
RUN apk --no-cache add ca-certificates

# Create directories
RUN mkdir -p /usr/src/app/media /usr/src/app/db /usr/src/app/sql

# Copy binary from builder
COPY --from=builder /app/main .

# Copy the SQL directory so we can run migrations !!!
COPY --from=builder /app/sql ./sql

# Copy entrypoint script
COPY entrypoint.sh .
RUN chmod +x entrypoint.sh

# Create non-root user
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
RUN chown -R appuser:appgroup /usr/src/app

USER appuser

EXPOSE 5005

ENTRYPOINT ["./entrypoint.sh"]
CMD ["./main"]