# syntax=docker/dockerfile:1
FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY . .
RUN go build -o server main.go

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /src/server .
EXPOSE 8080
CMD ["./server"]