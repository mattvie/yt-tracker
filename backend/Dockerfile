# --- Build Stage ---
# This stage builds the Go application and installs 'air' for live-reloading.
FROM golang:1.25-alpine AS build

# Install Git (for Go modules) and Air (for live-reloading)
RUN apk add --no-cache git
RUN go install github.com/air-verse/air@latest

# Set the working directory inside the container
WORKDIR /app

# Copy Go module files
COPY go.mod go.sum ./
# Download dependencies
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the Go application for the 'dev' command in .air.toml
RUN go build -o ./tmp/main ./cmd/main.go

# --- Development Stage ---
# This is the stage that 'docker-compose.yml' will use.
# It starts from the 'build' stage and runs 'air'
FROM build AS development
WORKDIR /app
# This command is run by docker-compose.yml
CMD ["air", "-c", ".air.toml"]


# --- Production Stage (Optional, but good practice) ---
# If you ever want to build a small, optimized production image, you can.
# You would run: docker build -t my-prod-image . --target=production
FROM alpine:latest AS production

# Set a non-root user
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
USER appuser

WORKDIR /app

# Copy the static binary from the build stage
COPY --from=build /app/tmp/main .
# Copy database migrations
COPY --from=build /app/database/migrations ./database/migrations

# Expose the port
EXPOSE 8080

# Run the compiled binary
CMD ["./main"]
