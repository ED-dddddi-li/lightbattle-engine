# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY server/ ./server/
RUN CGO_ENABLED=0 GOOS=linux go build -o /lightbattle ./server/main.go

# Runtime stage
FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /lightbattle .
COPY client/ ./client/

EXPOSE 8080

CMD ["./lightbattle"]
