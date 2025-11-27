FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum /app/
COPY proto /app/proto
COPY analytics-service /app/analytics-service

RUN go mod download
RUN go build -o analytics-service ./analytics-service

FROM alpine:3.18
WORKDIR /app
COPY --from=builder /app/analytics-service .
EXPOSE 50053
ENTRYPOINT ["./analytics-service"]
