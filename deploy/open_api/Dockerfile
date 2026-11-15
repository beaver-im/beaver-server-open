FROM golang:1.25 AS builder

WORKDIR /build
COPY . .
RUN go mod download && CGO_ENABLED=0 GOOS=linux go build -o open ./app/open/open_api

FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /build/open .

CMD ["./open", "-f", "/etc/open.yaml"]
