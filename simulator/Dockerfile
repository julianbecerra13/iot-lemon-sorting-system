FROM golang:1.21-alpine AS builder

WORKDIR /build
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o banda-simulator .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /build/banda-simulator .

CMD ["./banda-simulator", "-url", "http://backend:8080/api/events"]
