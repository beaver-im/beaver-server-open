FROM golang:1.25 AS builder

WORKDIR /build
COPY . .
RUN go mod download && CGO_ENABLED=0 GOOS=linux go build -o openRpc ./app/open/open_rpc

FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /build/openRpc .

CMD ["./openRpc", "-f", "/etc/open.yaml"]
