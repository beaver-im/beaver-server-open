# 构建阶段：只负责把二进制编出来，镜像 tag 为 beaver_server_open
# 运行镜像见 deploy/Dockerfile（FROM beaver_server_open，按 BIN 取单个二进制）
FROM golang:alpine AS builder
LABEL stage=gobuilder

ENV CGO_ENABLED=0
ENV GOPROXY=https://goproxy.cn,direct

RUN apk add --no-cache tzdata

WORKDIR /build

COPY go.mod .
COPY go.sum .

COPY . .
RUN go mod tidy

# ==================== OPEN 相关服务 ====================
# open_api（开放平台网关 + 开发者控制台，21900）
RUN go build -ldflags="-s -w" -o open_api/open app/open/open_api/open.go
