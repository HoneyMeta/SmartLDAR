# 部署

## 用现成的镜像

`quickstart/docker-compose.yml` 用发布好的镜像 `ghcr.io/honeymeta/smartldar` 启动，不用源码，步骤写在文件开头。
镜像不带 LibreOffice，要导出 PDF 年报的用下面的方法自己构建。

## 从源码构建（Docker Compose）

需要 Docker 24+ 和 Docker Compose v2。在本目录：

```sh
cp .env.example .env          # 填 DB_PASSWORD；要 AI 就填 AI_*
docker compose up -d --build  # 首次构建约 5–10 分钟
# 建第一个单位和管理员（这个单位的管理员也负责安装标准包）
docker compose run --rm -e SMARTLDAR_ADMIN_PASSWORD='换成强密码' app admin create -org "单位名称" -kind agency -user admin
```

打开 `http://服务器:18650`。数据库结构在服务启动时自动升级。

- 数据：PostgreSQL 在卷 `pgdata`，照片、附件和外部标准包在卷 `appdata`（容器内 `/data`）。
- 备份：`docker compose exec app smartldar backup /data/backup-$(date +%F)`（数据库、照片附件和外部包，服务运行中也可以做），
  再把卷里的备份目录拷走；恢复到新建的空库用 `smartldar restore`，详见 `docs/deploy-guide.md` 第 7 节。
- 外部标准包：放在 `/data/packs/<key>/pack.yaml`（可带 `pack.yaml.sig`）后重启，或在网页“系统 › 标准与模板包”里安装。
- 年报 PDF：`.env` 里 `WITH_PDF=1` 后重新构建。
- 对外服务：放在 HTTPS 反向代理（Nginx、Caddy）后面，`PUBLIC_URL` 填 `https://` 开头的对外地址（安全 Cookie 随之开启）。
- 唯一的管理员忘记密码：`docker compose exec app smartldar admin reset-password -user admin`。

## 直接运行

一个可执行文件加一个 PostgreSQL（14 及以上）。环境变量见 `server/internal/config/config.go`：

```sh
export SMARTLDAR_DB_URL='postgres://smartldar:密码@127.0.0.1:5432/smartldar'
export SMARTLDAR_DATA=/var/lib/smartldar
smartldar serve
```

Windows 上同样，可用计划任务或服务包装程序开机启动。
