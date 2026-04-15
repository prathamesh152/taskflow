# ---Build the Go binary ---
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Copy the go module files and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the application code
COPY . .


RUN CGO_ENABLED=0 GOOS=linux go build -o api ./cmd/api

# --- Create production image ---
FROM alpine:latest

WORKDIR /app

# Copy the binary from the builder
COPY --from=builder /app/api .

# Copy the migrations folder
COPY --from=builder /app/migrations ./migrations

# Expose the port
EXPOSE 4000

# Command to run the executable
CMD ["./api"]