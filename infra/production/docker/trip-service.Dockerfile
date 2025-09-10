
FROM golang:1.23 AS builder

# Set working directory and copy files
WORKDIR /app
COPY . .

# Move into the trip-service directory
WORKDIR /app/services/trip-service

# Build the binary (adjust path because we're already in trip-service)
RUN CGO_ENABLED=0 GOOS=linux go build -o trip-service ./cmd

# ---- Final lightweight image ----
FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /root/
COPY --from=builder /app/services/trip-service/trip-service .

CMD ["./trip-service"]
