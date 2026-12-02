# 构建阶段：只负责把二进制编出来，镜像 tag 为 beaver_server_call
# 运行镜像见 deploy/Dockerfile（FROM beaver_server_call，按 BIN 取单个二进制）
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

# ==================== CALL 相关服务 ====================
# call_api（通话服务，21800）
RUN go build -ldflags="-s -w" -o call_api/call app/call/call_api/call.go
