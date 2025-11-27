FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum /app/
COPY proto /app/proto
COPY user-service /app/user-service

RUN go mod download
RUN go build -o user-service ./user-service

FROM alpine:3.18
WORKDIR /app
COPY --from=builder /app/user-service .
EXPOSE 50052
ENTRYPOINT ["./user-service"]
