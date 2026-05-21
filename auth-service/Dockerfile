FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod ./
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build -o service ./cmd/
FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Almaty
WORKDIR /app
COPY --from=builder /app/service .
COPY --from=builder /app/migrations ./migrations
EXPOSE 8081 50055
CMD ["./service"]
