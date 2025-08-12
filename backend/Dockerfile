FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o main /app/cmd/ && chmod +x main

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /app/main /main
ENTRYPOINT ["/main"]
