FROM golang:1.24.5-alpine AS builder

WORKDIR /app

# 安装必要的系统依赖
RUN apk add --no-cache git

# 复制 go mod 文件
COPY go.mod go.sum ./

# 设置Go代理为国内镜像
# ENV GOPROXY=https://goproxy.cn,direct
# ENV GOSUMDB=sum.golang.google.cn

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 构建应用
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd

# 运行阶段
FROM alpine:latest

WORKDIR /root/

# 安装 FFmpeg 和其他必要的系统依赖
RUN apk add --no-cache \
    ca-certificates \
    tzdata \
    librsvg \
    librsvg-dev \
    libwebp-tools \
    ffmpeg \
    && ln -s /usr/bin/rsvg-convert /usr/local/bin/rsvg-convert

# 从构建阶段复制二进制文件
COPY --from=builder /app/main .

# 复制模板和静态文件
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static

# 复制配置文件
COPY --from=builder /app/docker.env ./.env

# 创建必要的目录
RUN mkdir -p uploads logs

# 暴露端口
EXPOSE 8080

# 运行应用
CMD ["./main"]