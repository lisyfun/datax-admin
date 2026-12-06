# 第一阶段：最终镜像
FROM nginx:1.26-alpine

# 设置工作目录
WORKDIR /usr/share/nginx/html

# 环境变量
ENV TZ=Asia/Shanghai \
    LANG=C.UTF-8

# 安装依赖
# 创建非 root 运行用户：容器内应用与 nginx 均以 app 用户运行，
# 降低 Shell 任务等应用层漏洞被利用后直接获得 root 权限的风险。
RUN apk add --no-cache tzdata bash curl openssh-client libcap && \
    cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    echo "Asia/Shanghai" > /etc/timezone && \
    addgroup -g 10001 -S app && \
    adduser -u 10001 -S -G app -h /app -s /sbin/nologin app && \
    mkdir -p /app/logs /app/bin /app/data && \
    chown -R app:app /var/cache/nginx /var/log/nginx && \
    setcap cap_net_bind_service=+ep /usr/sbin/nginx

# 参数定义
ARG BINARY_NAME=datax-admin
ARG BINARY_VERSION=linux-amd64
ARG DATAX_VERSION=linux-amd64
ARG CONFIG_FILE=./config-mysql.yaml


# 复制前端构建产物
COPY ./web/dist ./

# 复制后端二进制文件和配置
COPY ./bin/${BINARY_NAME}-${BINARY_VERSION} /app/${BINARY_NAME}
COPY ./datax/datax-${DATAX_VERSION} /app/bin/datax
COPY ${CONFIG_FILE} /app/config.yaml

# 复制 Nginx 配置和启动脚本
COPY docker/nginx.conf /etc/nginx/nginx.conf
COPY docker/start.sh /app/start.sh

# 设置工作目录
WORKDIR /app

# 设置可执行权限并交给非 root 用户。
# 静态资源、日志、数据目录均归属 app（uid/gid 10001），
# 挂载卷时请保持相同属主（例如在宿主机执行 chown -R 10001:10001 logs data）。
RUN chmod +x /app/${BINARY_NAME} /app/bin/datax /app/start.sh && \
    chown -R app:app /app /usr/share/nginx/html && \
    chmod 750 /app/logs && chmod 700 /app/data

# 以非 root 用户运行（应用与 nginx 均为 uid 10001）
USER app

# 暴露端口
EXPOSE 80

# 健康检查
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
  CMD curl -f http://localhost/datax/api/v1/ping || exit 1

# 启动命令
CMD ["sh", "/app/start.sh"]