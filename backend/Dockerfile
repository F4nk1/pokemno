# Build stage
FROM golang:1.27-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /pokemno-api ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /pokemno-migrate ./cmd/migrate

# Runtime stage
FROM alpine:3.21
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
WORKDIR /app
COPY --from=builder /pokemno-api /app/pokemno-api
COPY --from=builder /pokemno-migrate /app/pokemno-migrate
COPY --from=builder /app/data /app/data
EXPOSE 8080
ENTRYPOINT ["/app/pokemno-api"]
