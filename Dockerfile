# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o api-merger .

# Runtime stage - scratch for minimal image
FROM scratch

WORKDIR /app

COPY --from=builder /app/api-merger .
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

EXPOSE 5185

ENTRYPOINT ["./api-merger"]
