FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go mod tidy && go build -o app ./cmd/app

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/app .
COPY .env .env
COPY --from=builder /app/migrations ./migrations
CMD ["./app"]
