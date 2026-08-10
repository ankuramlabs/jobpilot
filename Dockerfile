# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Cache module downloads.
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build.
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /jobpilot ./cmd/jobpilot

# Runtime stage
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /jobpilot /usr/local/bin/jobpilot

EXPOSE 8080

ENTRYPOINT ["jobpilot"]