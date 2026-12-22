# 蜂元智能LDAR（SmartLDAR）服务端镜像。在仓库根目录构建：
#   docker build -f deploy/Dockerfile -t smartldar .
#   docker build -f deploy/Dockerfile --build-arg WITH_PDF=1 -t smartldar:pdf .   # 带 LibreOffice，年报可出 PDF

# 1. 网页（在构建机的平台上构建，产物与平台无关）
FROM --platform=$BUILDPLATFORM node:22-bookworm-slim AS web
WORKDIR /src
RUN corepack enable && corepack prepare pnpm@10 --activate
COPY web/package.json web/pnpm-lock.yaml web/
RUN cd web && pnpm install --frozen-lockfile
COPY web/ web/
RUN mkdir -p server/internal/webui/dist && cd web && pnpm build

# 2. 服务端（纯 Go，无 CGO；在构建机上交叉编译出目标平台的可执行文件）
FROM --platform=$BUILDPLATFORM golang:1.26-bookworm AS server
WORKDIR /src/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
COPY --from=web /src/server/internal/webui/dist/ internal/webui/dist/
ARG VERSION=dev
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags "-s -w -X github.com/HoneyMeta/SmartLDAR/server/internal/app.Version=${VERSION}" -o /out/smartldar ./cmd/smartldar

# 3. 运行
FROM debian:bookworm-slim
ARG WITH_PDF=0
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates \
 && if [ "$WITH_PDF" = "1" ]; then apt-get install -y --no-install-recommends libreoffice-writer-nogui fonts-noto-cjk; fi \
 && rm -rf /var/lib/apt/lists/* \
 && useradd --system --home /data --shell /usr/sbin/nologin smartldar \
 && mkdir -p /data && chown smartldar /data
COPY --from=server /out/smartldar /usr/local/bin/smartldar
ENV SMARTLDAR_ADDR=0.0.0.0:18650 \
    SMARTLDAR_DATA=/data \
    SMARTLDAR_TZ=Asia/Shanghai \
    HOME=/data
USER smartldar
VOLUME ["/data"]
EXPOSE 18650
HEALTHCHECK --interval=30s --timeout=6s --start-period=30s CMD ["/usr/local/bin/smartldar", "health"]
ENTRYPOINT ["/usr/local/bin/smartldar"]
CMD ["serve"]
