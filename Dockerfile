# --- Build Stage ---
FROM golang:1.25.4-alpine AS builder

WORKDIR /app

# Install git + bash + ca-certificates
RUN apk add --no-cache git bash ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build the Go app (main.go is in root)
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# --- Runtime Stage ---
FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app .
COPY .env .env

EXPOSE 1323

ENTRYPOINT ["./main"]
CMD ["seed"]
