
FROM golang:1.21 AS builder
WORKDIR /app
COPY . .
RUN go mod init account-service && go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o account-service ./src/cmd/main

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/account-service .
COPY env_sample .env
EXPOSE 8080
CMD ["./account-service"]
