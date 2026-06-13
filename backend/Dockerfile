# 多阶段构建：编译 → alpine 运行时
# 使用阿里云/1ms 镜像源加速（中国大陆环境）

# ===== 构建阶段 =====
FROM docker.1ms.run/library/golang:1.26-alpine AS build

# 设置代理加速
ENV GOPROXY=https://goproxy.cn,direct
ENV GOSUMDB=off

# 时区数据
RUN apk add --no-cache tzdata

WORKDIR /src

# 复制源码
WORKDIR /src
COPY . .

# tidy 会自动补全 go.sum（首次构建）和下载所有依赖
RUN go mod tidy
# 编译
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/api ./cmd/api

# ===== 运行时 =====
FROM docker.1ms.run/library/alpine:3.20

# 时区 + ca-certs（HTTPS + tzdata）
RUN apk add --no-cache ca-certificates tzdata && \
    cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    echo "Asia/Shanghai" > /etc/timezone && \
    addgroup -S app && adduser -S app -G app

WORKDIR /app
COPY --from=build /out/api /app/api
COPY --from=build /src/migrations /app/migrations

EXPOSE 8080
USER app
ENTRYPOINT ["/app/api"]
