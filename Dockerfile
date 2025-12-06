FROM golang:1.25.5-alpine3.23 AS builder
WORKDIR /app
COPY . .
RUN go build -o ./main ./main.go

FROM alpine:latest AS runner
WORKDIR /app
COPY --from=builder /app/main .
EXPOSE 8080
CMD ["./main"]