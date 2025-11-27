FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum /app/
COPY proto /app/proto
COPY task-service /app/task-service

RUN go mod download
RUN go build -o task-service ./task-service

FROM alpine:3.18
WORKDIR /app
COPY --from=builder /app/task-service .
EXPOSE 50051
ENTRYPOINT ["./task-service"]
