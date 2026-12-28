# 蜂元智能LDAR（SmartLDAR）部署说明

适用于 0.3.0。可执行文件、Android 安装包和 Windows 体验包在 [Releases](https://github.com/HoneyMeta/SmartLDAR/releases) 下载，也可以从源码构建。

文中的命令、端口、环境变量和默认值都按仓库代码核对过。没有把握的地方列在第 11 节“待确认”。

## 1. 部署方式与硬件

### 1.1 系统组成

| 组成 | 说明 |
|---|---|
| 服务端 | 一个可执行文件 `smartldar`，网页打包在里面。默认端口 18650，只提供 HTTP。 |
| 数据库 | PostgreSQL 14 及以上。Docker Compose 用 `postgres:18`。不需要安装扩展插件。 |
| 数据目录 | 照片和附件（`files/`）、缩略图缓存（`thumbs/`）、外部标准包和模板包（`packs/`）。 |
| LibreOffice（可选） | 把 Word 报告转成 PDF。不装也能用，只是只能下载 Word。 |
| 模型服务（可选） | 任何 OpenAI 兼容接口。不配置时 AI 功能关闭，其余功能照常。 |
| 手机端（可选） | Android App：离线执行检测任务、直连仪器读数、维修复测、质控记录。 |

### 1.2 两种部署方式

只是想看看系统长什么样，不用部署：下载 Windows 体验包（文件名带 `trial`），解压后双击即可，见 3.7。正式使用选下面一种：

| 方式 | 适合 | 要点 |
|---|---|---|
| Docker Compose（推荐） | 能运行 Linux 容器的服务器 | 一次启动 PostgreSQL 和服务端两个容器。用现成的镜像（2.10），或在本机从源码构建（2.1～2.3）；构建时 `WITH_PDF=1`，镜像自带 LibreOffice 和中文字体 |
| 直接运行可执行文件 | 已有 PostgreSQL，或只能用 Windows 服务器 | 自己装 PostgreSQL、自己配开机启动；要出 PDF 需自己装 LibreOffice |

在部分 Windows 服务器上，用 LibreOffice 转 PDF 每份约 50 秒（见 3.6）。经常要出 PDF 的，优先用 Docker 部署。

### 1.3 硬件参考

仓库里只有一组性能验收数据（`docs/performance.md`），没有给出最低配置。可以参考这组数据：

| 项目 | 验收环境 |
|---|---|
| CPU | Intel Core i5-13400F（16 逻辑核） |
| 内存 | 32 GB |
| 操作系统 | Windows |
| 数据库 | PostgreSQL 18.7，与服务端在同一台机器；shared_buffers 512MB，work_mem 4MB，其余为默认值 |
| 数据规模 | 1 家企业，100 800 个密封点；5 年检测记录 1 495 640 条，维修 22 003 条 |
| 结果 | 17 个主要页面 P95 都在 1 秒内。最慢的是年度报告预览（P95 约 0.93～0.95 秒）和合规自查（P95 约 0.76～0.89 秒） |

- 合规自查结果缓存在服务进程内存里，测试时服务的堆内存约 300 MB。
- 数据库和服务分开部署、或机器较弱时，年度报告预览可能超过 1 秒。
- 单个照片或附件最大 40 MB。按实际照片量给数据目录留空间。

### 1.4 端口

| 端口 | 用途 |
|---|---|
| 18650/TCP | 网页、接口、手机端、MCP 端点（`/api/mcp`）都走这一个端口 |
| 5432/TCP | PostgreSQL。Docker Compose 部署时不映射到宿主机 |
| 自选（可选） | `SMARTLDAR_PPROF` 性能诊断接口，只接受回环地址，默认关闭 |

## 2. Docker Compose 部署

### 2.1 准备

- Docker 24+ 和 Docker Compose v2。
- 构建镜像时要联网，下载 Node.js、Go 依赖和 Debian 软件包。首次构建约 5～10 分钟。
- 服务器不能联网时，可以在能联网的机器上构建好 `smartldar:<VERSION>` 镜像，连同 `postgres:18-bookworm` 镜像一起用 `docker save` / `docker load` 拷过去。

### 2.2 取代码、填写 .env

```sh
git clone https://github.com/HoneyMeta/SmartLDAR.git
cd SmartLDAR/deploy
cp .env.example .env
```

编辑 `.env`：

| 变量 | 作用 | 默认 | 必填 |
|---|---|---|---|
| `DB_PASSWORD` | 数据库密码 | 无 | 必填，不填时 Compose 报错退出 |
| `HTTP_PORT` | 宿主机上对外的端口 | `18650` | 否 |
| `PUBLIC_URL` | 传给 `SMARTLDAR_PUBLIC_URL`：用户在浏览器里打开的地址，如 `https://ldar.example.com`。作用见 4.2 | 空 | 经反向代理对外时填 |
| `SECURE_COOKIE` | 传给 `SMARTLDAR_SECURE_COOKIE`。留空时按 `PUBLIC_URL` 定：以 `https://` 开头就开启 | 空 | 否 |
| `WITH_PDF` | 设为 `1` 时镜像装 LibreOffice 和中文字体，可出 PDF；镜像约增大 600 MB | `0` | 否 |
| `VERSION` | 版本号：写进程序（登录页显示），也是镜像标签 `smartldar:<VERSION>` | `dev` | 否 |
| `AI_BASE_URL`、`AI_API_KEY`、`AI_MODEL`、`AI_VISION_MODEL`、`AI_MONTHLY_TOKENS` | 传给对应的 `SMARTLDAR_AI_*`，见第 5 节。不填则不启用 AI | 空；上限 `0` | 否 |

关于数据库密码：

- 密码会原样拼进连接串 `postgres://smartldar:<DB_PASSWORD>@db:5432/smartldar`。只用字母和数字，避免 `@`、`:`、`/`、`?`、`#`、`%` 等字符。可以用 `openssl rand -hex 24` 生成。
- PostgreSQL 官方镜像只在数据卷第一次初始化时设置密码。之后再改 `.env` 里的 `DB_PASSWORD`，数据库里的密码不会跟着变，要先在数据库里改。
- `.env` 里有密码，不要提交到仓库（仓库的 `.gitignore` 已忽略 `.env`）。

### 2.3 构建并启动

```sh
docker compose up -d --build
docker compose ps          # db 和 app 都在运行；app 过一会儿显示 healthy
docker compose logs app    # 看启动日志
```

服务启动时自动建表、升级数据库结构，不需要手动执行迁移。

### 2.4 创建第一个单位和管理员

系统没有默认账号。第一个管理员用命令创建：

```sh
docker compose run --rm -e SMARTLDAR_ADMIN_PASSWORD='<强密码>' app admin create -org "单位名称" -kind agency -user admin
```

| 参数 | 说明 | 默认 |
|---|---|---|
| `-org` | 单位名称 | 必填 |
| `-kind` | `agency`：第三方检测机构；`enterprise`：企业自己开展 LDAR，同时建一条同名的企业记录 | `enterprise` |
| `-user` | 登录名 | `admin` |
| `-name` | 显示名 | `管理员` |
| `SMARTLDAR_ADMIN_PASSWORD` | 密码，至少 8 位 | 必填 |

- 第一个建的单位是服务器所有者：只有它的管理员能安装、卸载标准包和模板包（第 6 节）。先建自己的单位。
- 各单位的数据互相隔离。要在同一台服务器上再建单位，再运行一次 `admin create`；网页上不能建单位。登录名在整台服务器内唯一。
- 命令里的密码会留在 shell 历史里。建完后清理历史，或登录后在“我的账号”里改密码。

### 2.5 访问

浏览器打开 `http://服务器地址:18650`（端口按 `HTTP_PORT`），用刚建的账号登录。登录页显示程序版本号。

### 2.6 数据卷

| 卷 | 容器内路径 | 内容 |
|---|---|---|
| `smartldar_pgdata` | `/var/lib/postgresql` | 数据库 |
| `smartldar_appdata` | `/data` | 照片和附件、缩略图缓存、外部包；在容器里做的备份也默认放这里 |

- `docker compose down` 保留数据卷。`docker compose down -v` 会删除数据卷，也就删除了全部数据。
- 容器内以 `smartldar` 用户运行，`HOME` 为 `/data`。

### 2.7 设置 .env 以外的环境变量

`docker-compose.yml` 只传了常用的几项。要设 `SMARTLDAR_TZ`、`SMARTLDAR_AI_TIMEOUT_SECONDS`、`SMARTLDAR_DEMO`、`SMARTLDAR_DEBUG` 等（全表见第 4 节），在 `deploy/` 下新建 `docker-compose.override.yml`，Compose 会自动合并，不用改仓库里的文件：

```yaml
services:
  app:
    environment:
      SMARTLDAR_AI_TIMEOUT_SECONDS: "180"
```

改完运行 `docker compose up -d`。环境变量只在服务启动时读取。

### 2.8 HTTPS 与反向代理

服务端只提供 HTTP。在可信网络以外访问，或手机经公网连接时，放在 HTTPS 反向代理（Nginx、Caddy 等）后面：

1. `.env` 里设 `PUBLIC_URL=https://ldar.example.com`。
   - 地址以 `https://` 开头时自动开启安全 Cookie：登录 Cookie 带 Secure 标记，响应带 HSTS 头（一年）。之后网页只能经 HTTPS 登录。确实要关时设 `SECURE_COOKIE=0`。
   - 设了 `PUBLIC_URL` 后，浏览器发来的登录、保存、删除等请求，来源必须是这个地址，否则返回 403“请求来源与服务器地址不符”。所以网页只用这一个地址打开：用内网 IP 或别的域名打开时能看到登录页，但登录不了。手机 App 不受影响。
2. 代理和服务在同一台机器时，可以把 `HTTP_PORT` 写成 `127.0.0.1:18650`，端口只开在本机回环地址上，外部只能经代理访问。
3. 代理的上传大小和超时要放宽：照片附件单个最大 40 MB，包压缩包最大 50 MB；PDF 转换单份最长 3 分钟，模型调用默认最长 120 秒。
4. 服务端对登录接口没有按来源地址限流。对公网开放时，在代理上给 `/api/auth/login` 限流。

Nginx 示例：

```nginx
# 放在 http { } 块里
limit_req_zone $binary_remote_addr zone=smartldar_login:10m rate=10r/m;

server {
    listen 443 ssl;
    server_name ldar.example.com;
    ssl_certificate     /etc/nginx/ssl/ldar.example.com.pem;
    ssl_certificate_key /etc/nginx/ssl/ldar.example.com.key;

    client_max_body_size 64m;
    proxy_read_timeout   300s;

    location = /api/auth/login {
        limit_req zone=smartldar_login burst=10 nodelay;
        proxy_pass http://127.0.0.1:18650;
        proxy_set_header Host $host;
    }
    location / {
        proxy_pass http://127.0.0.1:18650;
        proxy_set_header Host $host;
    }
}
```

Caddy 示例：

```
ldar.example.com {
    reverse_proxy 127.0.0.1:18650
}
```

### 2.9 演示数据（可选）

```sh
docker compose run --rm -e SMARTLDAR_ADMIN_PASSWORD='<演示账号密码>' app seed-demo
```

- 要先建管理员。演示企业“示例炼化有限公司（演示）”建在最早创建的管理员所在的单位下。
- 同时建 6 个演示账号：`demo-archivist`、`demo-detector`、`demo-qc`、`demo-repair`、`demo-manager`、`demo-client`。密码取 `SMARTLDAR_ADMIN_PASSWORD`；没设时是随机密码，无法登录。
- 已有演示数据时不会重复导入。
- 数据全部虚构。**不要在生产库里运行。**
- 演示环境可设 `SMARTLDAR_DEMO=1`（见 2.7），登录页和页面顶部会标“演示环境”。

### 2.10 用现成的镜像

每个版本都发布镜像 `ghcr.io/honeymeta/smartldar:<版本>`（amd64、arm64），可以匿名拉取。不用下载源码，也不用在服务器上构建：

```sh
mkdir smartldar && cd smartldar
curl -fLO https://github.com/HoneyMeta/SmartLDAR/releases/latest/download/docker-compose.yml
echo "DB_PASSWORD=$(openssl rand -hex 24)" > .env
docker compose up -d
```

接着按 2.4 建管理员。和从源码构建的区别：

- 镜像里没有 LibreOffice，不能直接出 PDF（可以下载 Word 版）。要出 PDF 的，从源码构建并设 `WITH_PDF=1`。
- `.env` 里的变量与 2.2 相同，但没有 `WITH_PDF`；`VERSION` 是要用的镜像版本。Release 里下载的文件已经写好对应的版本，仓库里的 `deploy/quickstart/docker-compose.yml` 默认用 `latest`。
- 另有两个变量用来换镜像地址：`IMAGE`（服务端，不带版本）和 `DB_IMAGE`（PostgreSQL，带版本）。拉不动镜像时换成能访问的镜像站，或单位内部的镜像仓库。镜像站由第三方提供，用之前先确认本单位允许。
- 升级：先备份（7.2），把 `.env` 里的 `VERSION` 改成新版本号（没有这一行就加上），再运行 `docker compose pull && docker compose up -d`。
- 数据卷和从源码构建的相同（`smartldar_pgdata`、`smartldar_appdata`）。同一台机器上两种方式只用一种，不要同时启动。

## 3. 不用 Docker

### 3.1 发布包或自己构建

发布包由 `node deploy/release.mjs --version <版本号>` 生成（需要 Go 1.26、Node.js 22 和 pnpm 10）：

| 文件 | 内容 |
|---|---|
| `smartldar-<版本>-linux-amd64.tar.gz`、`-linux-arm64.tar.gz` | 可执行文件（网页已编进去）、许可文件、文档；另有 `smartldar.service`、`smartldar.env.example`（见 3.4） |
| `smartldar-<版本>-windows-amd64.zip` | 同上；另有 `run-smartldar.ps1`、`smartldar.env.example`（见 3.5） |
| `smartldar-<版本>-src.tar.gz` | 源码，用于没有 git 时 Docker 构建 |
| `smartldar-<版本>-windows-amd64-trial.zip` | Windows 体验包，自带 PostgreSQL 和演示数据（见 3.7） |
| `SHA256SUMS` | 以上文件的 SHA-256，下载后先核对 |

也可以从源码构建：

```sh
git clone https://github.com/HoneyMeta/SmartLDAR.git
cd SmartLDAR/web
corepack enable && corepack prepare pnpm@10 --activate
pnpm install --frozen-lockfile
pnpm build                  # 输出到 server/internal/webui/dist，下一步编进可执行文件
cd ../server
CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -X github.com/HoneyMeta/SmartLDAR/server/internal/app.Version=<版本号>" \
  -o smartldar ./cmd/smartldar
./smartldar version
```

- 先构建网页，再构建服务端。没有网页构建产物时，程序只提供接口，打开首页没有页面。
- 纯 Go、不用 CGO，可以交叉编译。Windows 版加 `GOOS=windows GOARCH=amd64`，输出 `smartldar.exe`。

### 3.2 PostgreSQL 建库

PostgreSQL 14 及以上，不需要扩展插件。用超级用户执行：

```sql
CREATE ROLE smartldar LOGIN PASSWORD '<数据库密码>';
CREATE DATABASE smartldar OWNER smartldar ENCODING 'UTF8';
```

- 让 `smartldar` 成为库的所有者即可。表由程序首次启动时自己建。
- 连接串：`postgres://smartldar:<数据库密码>@127.0.0.1:5432/smartldar?sslmode=disable`。
  - 密码里有 `@`、`:`、`/` 等字符时，要按 URL 规则转义（如 `@` 写成 `%40`）。
  - 数据库在另一台机器上时，按数据库的 TLS 配置把 `sslmode` 改成 `require` 或更严格的值。
- 程序的连接池至少 8 个连接。数据库的 `max_connections` 要留够。

### 3.3 首次运行（Linux）

```sh
export SMARTLDAR_DB_URL='postgres://smartldar:<数据库密码>@127.0.0.1:5432/smartldar?sslmode=disable'
export SMARTLDAR_DATA=/var/lib/smartldar
export SMARTLDAR_ADMIN_PASSWORD='<强密码>'
smartldar admin create -org "单位名称" -kind agency -user admin
unset SMARTLDAR_ADMIN_PASSWORD
smartldar serve
```

- `SMARTLDAR_ADDR` 默认是 `127.0.0.1:18650`，只有本机能访问。局域网里直接访问要设成 `0.0.0.0:18650`；放在本机反向代理后面就保留默认。
- `SMARTLDAR_DATA` 默认是当前工作目录下的 `data`。写成绝对路径，避免换个目录启动就找不到数据。
- 所有用数据库的子命令（`admin`、`db`、`backup`、`restore`、`audit` 等）都要同样的 `SMARTLDAR_DB_URL` 和 `SMARTLDAR_DATA`。
- `admin create` 的参数和第一个单位的说明见 2.4。

### 3.4 Linux：作为 systemd 服务运行

建用户和目录：

```sh
sudo useradd --system --home /var/lib/smartldar --shell /usr/sbin/nologin smartldar
sudo install -d -o smartldar -m 750 /var/lib/smartldar
sudo install -m 755 smartldar /usr/local/bin/smartldar
sudo install -d /etc/smartldar
```

下面两个文件在 Linux 发布包里就有（`smartldar.env.example`、`smartldar.service`），仓库里在 `deploy/linux/`。

`/etc/smartldar/smartldar.env`（属主 `root:smartldar`，权限 640）：

```
SMARTLDAR_DB_URL=postgres://smartldar:<数据库密码>@127.0.0.1:5432/smartldar?sslmode=disable
SMARTLDAR_ADDR=127.0.0.1:18650
SMARTLDAR_DATA=/var/lib/smartldar
SMARTLDAR_TZ=Asia/Shanghai
HOME=/var/lib/smartldar
```

`/etc/systemd/system/smartldar.service`：

```ini
[Unit]
Description=SmartLDAR
After=network-online.target postgresql.service
Wants=network-online.target

[Service]
User=smartldar
EnvironmentFile=/etc/smartldar/smartldar.env
ExecStart=/usr/local/bin/smartldar serve
Restart=on-failure
RestartSec=5
NoNewPrivileges=true
ProtectSystem=full
PrivateTmp=true

[Install]
WantedBy=multi-user.target
```

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now smartldar
journalctl -u smartldar -f
```

- 服务收到停止信号后最多等 10 秒处理完正在进行的请求。
- 以服务用户执行子命令：

```sh
sudo -u smartldar bash -c 'set -a; . /etc/smartldar/smartldar.env; set +a; exec smartldar db status'
```

### 3.5 Windows

1. 按 3.1 取得或构建 `smartldar.exe`，按 3.2 装 PostgreSQL 并建库。
2. PowerShell 里首次运行：

```powershell
$env:SMARTLDAR_DB_URL = 'postgres://smartldar:<数据库密码>@127.0.0.1:5432/smartldar?sslmode=disable'
$env:SMARTLDAR_DATA   = 'C:\ProgramData\SmartLDAR\data'
$env:SMARTLDAR_ADMIN_PASSWORD = '<强密码>'
.\smartldar.exe admin create -org "单位名称" -kind agency -user admin
Remove-Item Env:SMARTLDAR_ADMIN_PASSWORD
.\smartldar.exe serve
```

- 程序自带时区数据，Windows 上 `Asia/Shanghai` 也能用。
- 发布包里的 `run-smartldar.ps1` 从同目录的 `smartldar.env`（按 `smartldar.env.example` 填写，每行 `变量=值`）读取设置再启动程序，省得每次设环境变量：

```powershell
powershell -ExecutionPolicy Bypass -File run-smartldar.ps1                  # 运行服务
powershell -ExecutionPolicy Bypass -File run-smartldar.ps1 db status        # 其他子命令
```

- 开机启动：用计划任务以 SYSTEM 身份在开机时运行 `run-smartldar.ps1`，注册命令写在脚本开头的注释里。也可以用服务包装程序。
- 以服务或远程会话方式运行时，LibreOffice 每次转 PDF 要多等约 50 秒（见 3.6）。

### 3.6 PDF 转换（LibreOffice）

年度报告、检测报告、维修工单、仪器与本底记录都可以下载 PDF。PDF 由 LibreOffice 从 Word 转换。没装时只能下载 Word，界面提示“未配置 LibreOffice（SMARTLDAR_SOFFICE），无法生成 PDF；可先下载 Word 版”。

程序按这个顺序找 LibreOffice：

1. 环境变量 `SMARTLDAR_SOFFICE` 指定的路径；
2. `PATH` 里的 `soffice`、`libreoffice`；
3. 固定位置：`C:\Program Files\LibreOffice\program\soffice.exe`、`/usr/bin/soffice`、`/Applications/LibreOffice.app/Contents/MacOS/soffice`。

安装：

- Docker：`.env` 里 `WITH_PDF=1`，再 `docker compose up -d --build`。镜像装的是 `libreoffice-writer-nogui` 和中文字体 `fonts-noto-cjk`。
- Debian/Ubuntu：`sudo apt-get install --no-install-recommends libreoffice-writer-nogui fonts-noto-cjk`（与镜像相同）。其他系统装 LibreOffice Writer，并装中文字体。
- Windows：装 LibreOffice。装在默认位置时不用设 `SMARTLDAR_SOFFICE`。

运行方式：

- 一次只转一份，其他请求排队等待。
- 每份最长 3 分钟，超时或出错时提示“PDF 转换失败”，服务日志里有 `pdf conversion failed` 和 LibreOffice 的输出。
- 每次用独立的临时目录和 LibreOffice 配置目录，转完删除。

**Windows 服务器上的注意事项：** 在部分 Windows 服务器上，服务端以服务或 SSH 等远程会话方式运行时，LibreOffice 每次启动都有约 50 秒的固定等待，转换本身不到 1 秒。Linux 和 Docker 部署没有这个现象。所以在这类 Windows 服务器上每份 PDF 约需 50 秒，多人同时导出要依次等待。建议优先用 Docker 部署；在 Windows 上部署时，让用户先下载 Word 版。

### 3.7 体验模式（`smartldar trial`）

给想先看看的人用，不能当正式系统。它在一个文件夹里建一个私有的 PostgreSQL，写入虚构的演示数据，启动服务并打开浏览器；关掉窗口，数据库也一起停。

- Windows：下载 `smartldar-<版本>-windows-amd64-trial.zip`，整个解压后双击“双击开始体验.cmd”。包里带 PostgreSQL 18 的必要文件，不需要管理员权限，不写注册表，不装服务。
- Linux、macOS：装好 PostgreSQL 14 以上，运行 `smartldar trial`。找不到 PostgreSQL 程序时用 `SMARTLDAR_PG_BIN` 指定它的 `bin` 目录。

| 参数 | 说明 |
|---|---|
| `-dir 文件夹` | 数据放在哪里，默认是程序旁边的 `trial-data`。要用空文件夹 |
| `-port 端口` | 网页端口，默认 18650；被占用时自动用后面空闲的端口 |
| `-lan` | 允许局域网里的其他设备连接，例如手机端。默认只有本机能访问 |
| `-no-browser` | 不自动打开浏览器 |

账号和密码显示在窗口里，也存在 `trial-data/trial.json`。运行日志在 `trial-data/logs`。要从头再来，关掉窗口，删掉 `trial-data`。

Windows 上文件夹路径带中文时，数据库程序改用系统的短路径；磁盘没有开启短路径的，会在 `C:\ProgramData\SmartLDAR-trial` 临时建一个目录联接，正常退出时删除。

## 4. 环境变量

规则：

- 值会去掉首尾空格，空值视为没有设置。
- 开关类变量取 `1`、`true`、`yes`、`on` 为开，`0`、`false`、`no`、`off` 为关，其他值按默认处理。
- 只在启动时读取，改了要重启服务。

### 4.1 数据库

| 变量 | 作用 | 默认 | 必填 |
|---|---|---|---|
| `SMARTLDAR_DB_URL` | PostgreSQL 连接串，`postgres://用户:密码@主机:端口/库名`，可加 `?sslmode=...` | 无 | 必填（`serve`、`admin`、`db`、`backup`、`restore`、`audit`、`seed-demo` 等） |

### 4.2 监听、数据目录、时区、Cookie

| 变量 | 作用 | 默认 | 必填 |
|---|---|---|---|
| `SMARTLDAR_ADDR` | 监听地址和端口 | `127.0.0.1:18650`；Docker 镜像内为 `0.0.0.0:18650` | 否 |
| `SMARTLDAR_DATA` | 数据目录（照片附件、缩略图缓存、外部包） | 当前工作目录下的 `data`；Docker 镜像内为 `/data` | 建议填绝对路径 |
| `SMARTLDAR_TZ` | 时区（IANA 名称），业务日期和报告时间按它计算和显示 | `Asia/Shanghai` | 否 |
| `SMARTLDAR_SECURE_COOKIE` | 开：登录 Cookie 带 Secure，响应带 HSTS 头 | `SMARTLDAR_PUBLIC_URL` 以 `https://` 开头时开，否则关 | 否 |
| `SMARTLDAR_PUBLIC_URL` | 用户在浏览器里打开的地址（如 `https://ldar.example.com`），只看协议、主机和端口。设了以后，浏览器发来的修改类请求（含登录）带的 Origin 必须是这个地址，否则返回 403 | 空 | 经反向代理对外时建议填 |

### 4.3 AI 网关

| 变量 | 作用 | 默认 | 必填 |
|---|---|---|---|
| `SMARTLDAR_AI_BASE_URL` | OpenAI 兼容接口地址，写到 `/v1` 为止；末尾的 `/` 会去掉 | 空 | 用 AI 时必填 |
| `SMARTLDAR_AI_API_KEY` | API Key，以 `Authorization: Bearer` 发送；为空时不发 | 空 | 视模型服务 |
| `SMARTLDAR_AI_MODEL` | 文本模型名 | 空 | 用 AI 时必填 |
| `SMARTLDAR_AI_VISION_MODEL` | 识图模型名（自动标点用） | 同 `SMARTLDAR_AI_MODEL` | 否 |
| `SMARTLDAR_AI_MONTHLY_TOKENS` | 每月 token 上限，全服务器合计；`0` 为不限 | `0` | 否 |
| `SMARTLDAR_AI_TIMEOUT_SECONDS` | 单次模型调用超时（秒） | `120` | 否 |
| `SMARTLDAR_AI_ENABLED` | AI 总开关 | `SMARTLDAR_AI_BASE_URL` 和 `SMARTLDAR_AI_MODEL` 都设了就开 | 否；可设 `0` 强制关闭 |
| `SMARTLDAR_AI_REPLAY_DIR` | 开发和演示用：先从这个目录找事先录好的模型回答，找到就不调用模型。客户部署不要设置 | 空 | 否 |

### 4.4 PDF 转换

| 变量 | 作用 | 默认 | 必填 |
|---|---|---|---|
| `SMARTLDAR_SOFFICE` | LibreOffice 可执行文件路径 | 空，自动查找（见 3.6） | 否 |

### 4.5 演示

| 变量 | 作用 | 默认 | 必填 |
|---|---|---|---|
| `SMARTLDAR_DEMO` | 开：登录页和页面顶部标“演示环境”，`/api/health` 返回 `"demo": true`。不改变其他行为 | 关 | 否 |
| `SMARTLDAR_DEMO_PHOTOS` | `seed-demo` 用的照片目录（可带同名 `.json` 标注） | 空 | 否 |

### 4.6 诊断

| 变量 | 作用 | 默认 | 必填 |
|---|---|---|---|
| `SMARTLDAR_DEBUG` | 设任意值时输出 debug 级日志，包括每个 `/api/` 请求的方法、路径、状态和耗时 | 空 | 否 |
| `SMARTLDAR_PPROF` | 在该地址开 Go 性能分析接口，如 `127.0.0.1:6060`；只接受回环地址 | 空（关） | 否 |

### 4.7 只在命令行子命令里使用

| 变量 | 用于 | 作用 |
|---|---|---|
| `SMARTLDAR_ADMIN_PASSWORD` | `admin create`（必填，至少 8 位）；`seed-demo`（演示账号密码）；`seed-perf`、`perf-probe` | 管理员或测试账号的密码 |
| `SMARTLDAR_URL` | `mcp` | 服务地址，默认 `http://127.0.0.1:18650` |
| `SMARTLDAR_TOKEN` | `mcp` | API 令牌 |

`smartldar health` 只读 `SMARTLDAR_ADDR`；`smartldar pack list` 只读 `SMARTLDAR_DATA`。两者都不连数据库。

## 5. AI 模型接入

### 5.1 用到 AI 的功能

| 功能 | 用哪个模型 | 说明 |
|---|---|---|
| AI 助手（数字员工） | 文本模型 | 会调用系统的查询工具（OpenAI 的 tools 函数调用） |
| 年度报告分析段落起草 | 文本模型 | 起草后由人审定 |
| Excel 导入时识别列 | 文本模型 | 要求 JSON 输出 |
| AI 二开起草 | 文本模型 | 要求 JSON 输出 |
| 自动标点（预览版） | 识图模型 | 照片以 base64 data URL 发送 |

### 5.2 对模型服务的要求

- 服务端向 `<SMARTLDAR_AI_BASE_URL>/chat/completions` 发 POST，格式是 OpenAI Chat Completions。所以 `BASE_URL` 只写到 `/v1`，例如 `https://relay.example.com/v1`。
- 请求可能带 `response_format: {"type": "json_object"}`。模型服务返回 400 时，程序去掉这一项再试一次，不支持 JSON 模式的服务也能用。
- AI 助手的请求带 `tools` 和 `tool_choice: "auto"`。模型服务要支持函数调用（工具调用），助手才能查数据。
- 用量按响应里的 `usage`（`prompt_tokens`、`completion_tokens`）记账。不返回 `usage` 的服务记为 0，月度上限对它不起作用。

### 5.3 接云端模型

`.env`（不用 Docker 时设对应的 `SMARTLDAR_AI_*`）：

```
AI_BASE_URL=https://<模型服务地址>/v1
AI_API_KEY=<API Key>
AI_MODEL=<文本模型名>
AI_VISION_MODEL=<识图模型名，留空则用 AI_MODEL>
AI_MONTHLY_TOKENS=0
```

然后 `docker compose up -d` 让配置生效。

### 5.4 接本地部署的开源模型

用 vLLM、Ollama、llama.cpp 等部署的开源模型（如 Qwen），只要提供 OpenAI 兼容接口就能接：

```
AI_BASE_URL=http://gpu-host:8000/v1
AI_API_KEY=
AI_MODEL=<部署时的模型名>
AI_VISION_MODEL=<识图模型名>
```

- 本地服务不要求 key 时，`AI_API_KEY` 留空。
- Docker 部署时，容器里的 `localhost`、`127.0.0.1` 指容器自己。模型服务在宿主机或其他机器上时，填它的局域网地址或主机名。
- 业务数据只发到这台模型服务，不出内网。

### 5.5 识图模型与自动标点

- 自动标点把群组的现场照片发给识图模型，模型找出需要建档的密封点并标在图上。每个点都要人逐个确认。
- 没设 `AI_VISION_MODEL` 时用 `AI_MODEL`，这时 `AI_MODEL` 本身要能识图。
- 自动标点仍是预览版。

### 5.6 用量与上限

- 每次模型调用都记一条用量：时间、功能、模型、token 数、耗时、是否成功、错误信息（数据库表 `ai_usage`）。
- 本月用量在“系统 › 系统设置 › AI 网关”（需要系统设置权限）和“AI › 数字员工”页查看。
- `AI_MONTHLY_TOKENS` 大于 0 时：全服务器所有单位合计，按自然月统计输入和输出 token。达到上限后新的调用提示“本月 AI 用量已达预算上限”，下个月自动恢复。上限在每次调用前检查，最后一次调用可能略超。

### 5.7 开启与关闭

- `BASE_URL` 和 `MODEL` 都设了就开启。设 `SMARTLDAR_AI_ENABLED=0` 可强制关闭。
- 查看是否开启：启动日志 `SmartLDAR listening ... ai=true`；`/api/health` 的 `"ai"`；“系统 › 系统设置 › AI 网关”的状态。
- 关闭后 AI 相关按钮不可用，其余功能照常。

### 5.8 AI 的边界

- AI 不生成、不修改检测值、检测时间、检测人员、仪器编号和校准数据。
- AI 的改动先成为草稿（“AI › AI 待批”），人逐条批准后才生效。
- AI 提出的关键字段（如自动标点找到的密封点）由人逐个确认，没有“一键全部确认”。
- 排放核算和税额估算用于核对数据、发现问题，不是“少缴税”的工具。
- 开启 AI 后，含业务数据的内容（点位清单、自动标点的照片、报告数字）会发给模型服务。用可信的服务，或自己部署模型。

### 5.9 外部 AI 客户端（MCP）

- MCP 端点是 `/api/mcp`，用 API 令牌认证。令牌在网页“我的账号 › API 令牌”里创建，拥有创建人的全部权限和数据范围。查询类工具只读，起草类工具只生成草稿。
- 只支持 stdio 的 MCP 客户端，用 `smartldar mcp` 转接（不需要数据库）：

```sh
SMARTLDAR_URL=https://ldar.example.com SMARTLDAR_TOKEN=<API 令牌> smartldar mcp
# 或者从文件读令牌
smartldar mcp -url https://ldar.example.com -token-file /path/to/token.txt
```

## 6. 标准包与模板包

### 6.1 包的种类

- **标准包**：在国家标准之上叠加地方标准或行业要求。企业在“台账 › 企业”里选用适用的地方标准后，每条规则在国家标准和地方标准之间就严取值。
- **模板包**：带报告模板（Word）、装置模板（常见区域划分）和设备类别库，不含标准取值。
- **内置包**：国家标准库；上海、江苏、浙江、广东、天津、河北、河南、山东 8 个地方标准包；“通用模板包”。内置包编译在程序里，不能卸载，随程序升级更新。
- **外部包**：安装到数据目录的 `packs/<key>/` 下，对服务器上所有单位生效。

写包的规矩见 `server/params/packs/README.md`。

### 6.2 谁能安装

首个单位（第一个用 `admin create` 建的单位）里有系统设置权限的管理员。其他单位的管理员能看到包，不能安装或卸载。每次安装、卸载都记入审计日志。

### 6.3 在网页上安装

“系统 › 标准与模板包 › 安装包”，上传以下两种之一：

| 上传内容 | 限制 |
|---|---|
| `pack.yaml`，可另选签名文件 `pack.yaml.sig` | 不超过 4 MB；不能带报告模板文件 |
| `.zip` 包 | 不超过 50 MB，解压后合计也不超过 50 MB；最多 100 个条目，每个文件不超过 10 MB；只能有 `pack.yaml`、`pack.yaml.sig` 和 `reports/*.docx`；每个 `.docx` 要在 `pack.yaml` 的 `files` 里登记 sha256；每个模板都要通过模板检查（拒绝宏、嵌入对象、外部链接等） |

- 装好立即生效，不用重启。
- 再装同一个 key 的包就是升级。新版本去掉了企业在用的地方标准，或去掉了被设为默认的报告模板时，安装被拒，按提示先取消选用。
- 不能用内置包的 key。

### 6.4 直接放进数据目录

- 把包放在 `<SMARTLDAR_DATA>/packs/<key>/pack.yaml`（可带 `pack.yaml.sig`；模板包另有 `reports/*.docx`），重启服务后加载。Docker 部署时是容器内 `/data/packs/<key>/`。
- 加载失败的包会被跳过，服务照常启动，日志里有 `standard pack not loaded`。加载成功时日志有 `standard packs loaded`。
- 这种方式不经过网页安装时的升级检查，也不记审计日志。优先在网页上安装。
- 放之前可以先检查解压后的包目录：

```sh
smartldar pack verify <包目录>     # 能否加载、是否已签名
smartldar pack list               # 已加载的包；加载失败的列出原因
```

### 6.5 签名

- 蜂元发布的包附 `pack.yaml.sig`（Ed25519）。程序里内置受信公钥，验签通过的显示“已签名”。
- 没有签名文件的包也能装，显示“未签名（自定义）”。安装前核实来源。
- 带了签名文件但验签不通过（文件被改过，或不是受信密钥签的），安装被拒。
- 签名只覆盖 `pack.yaml`。模板文件由 `pack.yaml` 里登记的 sha256 间接覆盖；文件被改动后，这个模板不可用。
- `smartldar pack keygen`、`pack sign` 是给发包方用的。自己生成的密钥，要把公钥加进源码里的 `params.TrustedKeys` 并重新构建程序，包才会显示“已签名”。

### 6.6 卸载

在“标准与模板包”页点“卸载”。内置包不能卸载。有企业在用包里的地方标准，或包里的报告模板被任何单位设为默认时，拒绝卸载。

### 6.7 本单位的报告模板和资质章

各单位有系统设置权限的用户可以在“系统 › 报告模板”上传本单位的 Word 模板、设默认模板、上传资质章。这些只对本单位有效，存在数据库里，随备份一起备份，不需要服务器所有者权限。

## 7. 备份、恢复、升级、健康检查

### 7.1 命令行子命令

| 命令 | 作用 | 连数据库 |
|---|---|---|
| `serve` | 运行服务；启动时自动升级数据库结构 | 是 |
| `version` | 打印版本 | 否 |
| `db status` | 显示已执行的迁移数，列出待执行的迁移 | 是 |
| `db upgrade` | 只执行数据库迁移，不启动服务 | 是 |
| `admin create -org 名称 [-kind agency\|enterprise] [-user 登录名] [-name 显示名]` | 建单位和管理员，密码取 `SMARTLDAR_ADMIN_PASSWORD` | 是 |
| `admin reset-password -user 登录名` | 给这个账号设一个临时密码并打印出来（只显示这一次），同时解除锁定、结束它所有的登录会话；登录后必须改密码。记审计日志 | 是 |
| `backup 目录` | 备份数据库、照片附件和外部包，生成一个 zip | 是 |
| `restore 备份.zip` | 恢复到空库；同版本或较旧版本程序做的备份都可以 | 是 |
| `audit verify` | 重新计算审计日志哈希链 | 是 |
| `health` | 检查本机服务和它的数据库是否正常（容器健康检查用） | 否 |
| `pack list` / `pack verify 目录` / `pack sign 密钥文件 目录` / `pack keygen 密钥文件` | 管理标准包（见第 6 节） | 否 |
| `mcp [-url 地址] [-token-file 文件]` | 把 stdio MCP 客户端转接到服务端 | 否 |
| `seed-demo` | 导入虚构的演示数据；不要在生产库运行 | 是 |
| `seed-perf -points N -years N` / `perf-probe -url 地址 -user 用户 -n 次数` | 性能验收：造数据、测页面响应时间。`seed-perf` 只接受库名含 `perf` 的数据库 | `seed-perf` 是 |
| `eval-marking` | 开发用：用标注照片集评测自动标点（见 `eval/README.md`） | 否 |

Docker 部署时，在 `deploy/` 下用 `docker compose exec app smartldar <命令>`（服务运行中），或 `docker compose run --rm app <命令>`（另起一个临时容器）。

### 7.2 备份

`smartldar backup <目录>` 在目录下生成 `smartldar-backup-YYYYMMDD-HHMMSS.zip`。

| 包含 | 不包含 |
|---|---|
| 数据库里的业务表，含审计日志、AI 用量、报告模板、资质章、终端登记等 | 登录会话和 API 令牌：恢复后重新登录、重新创建令牌 |
| 数据目录的 `files/`（照片和附件）和 `packs/`（外部包） | 缩略图缓存 `thumbs/`：会自动重建 |
| `manifest.json`：程序版本、数据库结构版本、表清单 | |

所有表在同一个只读事务里导出，是同一时刻的数据，服务运行中也可以备份。照片附件在数据库导出之后复制，备份期间新上传的照片可能也会打进包里，不影响恢复。

Docker：

```sh
cd SmartLDAR/deploy
# 服务运行中备份
docker compose exec app smartldar backup /data/backups
# 拷到宿主机，再转存到别的机器或介质
docker compose cp app:/data/backups ./backups
```

- 备份文件放在数据卷 `smartldar_appdata` 里，要定期拷出并清理旧文件。只存在同一台服务器上的备份不算备份。
- 定时备份可以用宿主机的 cron，例如每天 2:30：

```
30 2 * * * cd /opt/SmartLDAR/deploy && docker compose exec -T app smartldar backup /data/backups
```

直接运行时：`smartldar backup /var/backups/smartldar`（运行用户要对目录有写权限）。

### 7.3 恢复

- `smartldar restore <备份.zip>` 只能恢复到**空库**（库里没有任何单位）。它按 zip 里 `manifest.json` 记录的结构版本，先把空库建到备份时的结构，导入数据，再升级到当前程序的版本；最后把照片附件和外部包写回 `SMARTLDAR_DATA` 下的 `files/` 和 `packs/`。
- 可以用同版本或更新版本的程序恢复。旧程序恢复新程序做的备份时会拒绝，报 `the backup comes from a newer program`。
- 恢复用的库要是**新建的、没被启动过的**：恢复前不要运行 `serve`、`admin create` 或 `seed-demo`。它们会建单位，或把库结构升级到当前版本；之后再恢复较旧的备份会报 `the database already has a newer schema`。这时删库重建再恢复。
- 恢复后：所有用户重新登录；API 令牌重新创建；手机端重新登录（手机上未上传的数据会保留）。可以运行一次 `smartldar audit verify` 检查审计日志。

Docker（在新环境里恢复）：

```sh
cd SmartLDAR/deploy
# .env 配好后只构建镜像、启动数据库；不要启动 app，也不要建管理员
docker compose build app
docker compose up -d db
chmod 644 /srv/backup/smartldar-backup-20261221-023000.zip   # 容器内的 smartldar 用户要能读
docker compose run --rm -v /srv/backup/smartldar-backup-20261221-023000.zip:/restore.zip:ro app restore /restore.zip
docker compose up -d
```

直接运行时：

```sh
# 先按 3.2 建一个空库（不要运行 serve），SMARTLDAR_DATA 指向新的数据目录
smartldar restore /srv/backup/smartldar-backup-20261221-023000.zip
smartldar serve
```

### 7.4 升级

数据库升级是自动的：

- `serve` 启动时按顺序执行尚未执行的迁移。每个迁移一个事务，并用 PostgreSQL 咨询锁防止多个进程同时执行。`admin create`、`seed-demo`、`restore` 也会先执行迁移。
- 也可以手动：`smartldar db status` 查看待执行的迁移，`smartldar db upgrade` 只执行迁移。
- 迁移出错时服务不启动，报 `migration NNNN_xxx.sql: ...`。出错的那个迁移已回滚，之前的保留。
- 已执行过的迁移文件被改动时，服务拒绝启动，报 `migration ... was changed after it was applied (checksum mismatch)`。
- 没有降级命令。要退回旧版本，用升级前的备份按 7.3 恢复到空库，再用旧版本程序运行。

Docker 升级步骤：

```sh
cd SmartLDAR
git pull                                   # 或换成新版本的源码
cd deploy
# 1. 先备份（7.2）
# 2. .env 里把 VERSION 改成新版本号
docker compose build app
docker compose run --rm app db status      # 看有哪些迁移要执行（可选）
docker compose up -d                       # 启动时自动执行迁移
docker compose logs app | grep applied     # 每执行一个迁移有一行 applied
```

直接运行时：先备份，停服务，替换可执行文件，再启动服务；日志里有 `applied ...` 行，`/api/health` 的 `version` 是新版本号。

### 7.5 健康检查

- `GET /api/health` 不需要登录，返回：

```json
{"ai":false,"demo":false,"ok":true,"version":"<版本号>"}
```

  `ok` 表示数据库能否在 2 秒内连通。数据库正常时 HTTP 状态码是 200；不通时是 503，`ok` 为 `false`。监控看状态码或 `ok` 字段都可以。
- `smartldar health` 向 `SMARTLDAR_ADDR`（默认 `127.0.0.1:18650`，`0.0.0.0` 换成 `127.0.0.1`）请求 `/api/health`，HTTP 200 返回 0，否则返回 1。Docker 镜像每 30 秒用它做一次健康检查，数据库断开时容器显示 unhealthy。
- 审计日志校验：`smartldar audit verify`，输出 `rows=条数 ok=true head=...`；哈希链断开时输出 `broken_at=序号` 并返回 1。网页“系统 › 审计日志”也能校验。

### 7.6 日志

- 日志是文本格式，输出到标准错误。Docker 用 `docker compose logs app`，systemd 用 `journalctl -u smartldar`。
- 启动时有一行 `SmartLDAR listening addr=... version=... ai=... demo=...`。
- 5xx 错误记为 error 级。要看每个接口请求，设 `SMARTLDAR_DEBUG=1`。

## 8. 手机端

### 8.1 安装包

- 手机端用 Flutter 开发，先做 Android，要求 Android 7.0（API 24）及以上。
- 签名的安装包在 [Releases](https://github.com/HoneyMeta/SmartLDAR/releases)，文件名以 `.apk` 结尾。也可以按 `mobile/README.md` 自己构建（需要 Flutter（Dart 3.10 及以上）和 Android SDK）：

```sh
cd mobile
flutter pub get
flutter build apk --debug
```

- 自己构建的安装包用你自己的密钥签名，不能覆盖安装 Releases 里的那个；换装前先把未上传的记录传完，再卸载旧的。

### 8.2 连接服务器

- 登录页填“服务器地址”、用户名和密码。地址没写 `http://` 或 `https://` 时自动补 `http://`，末尾的 `/` 会去掉。
- 测试网络以外只用 HTTPS（见 2.8）。App 允许明文 HTTP，只是为了方便测试环境。
- 手机要能访问服务端口（直连时 18650，经反向代理时通常是 443）。可以先用手机浏览器打开 `<服务器地址>/api/health` 试一下。
- 手机登录会话 30 天，到期重新登录。

### 8.3 离线使用

- 联网时下载任务包：任务、点位、群组照片、仪器、响应因子和质控参数。到现场后可以离线检测。
- 支持直连 EXPEC 3100（WiFi）、THB8021（蓝牙 BLE）读数，协议见 `docs/instruments.md`；商业版另支持 TVA2020 和 phx42（经典蓝牙）。
- 联网后按“先文件、后记录”上传。网络失败自动重试；重复上传不会产生重复记录。
- 被服务器拒收的记录列在“待处理”里，不自动重试。
- 登录失效时回到登录页，手机上未上传的数据保留。
- 检测记录只追加，上传后手机上不能改。录错的在网页上作废后重录。
- 泄漏判定、修复时限、检测周期都以服务端计算为准，手机上显示的阈值只作提示。

### 8.4 终端签名

- 首次登录后，手机生成 Ed25519 密钥对，私钥存在系统安全存储里，公钥登记到服务器。
- 每条检测记录由终端签名后上传，服务器验签。没签名的记录照收，但报告里按“未签名”统计。
- 查看和吊销：网页“系统 › 账号与角色”下方的“手机终端”列表，列出本单位登记过的手机：名称、使用人、登记时间、最近联网时间、已上传的记录数和状态。需要账号管理权限。
- 手机丢失或转给别人时，点这台手机的“吊销”，写明原因。吊销记审计日志，不能撤销。之后这台手机签名的记录一律拒收，在手机上列入“待处理”。
- 也可以用 API 令牌调用接口：`GET /api/admin/devices` 列出设备，`POST /api/admin/devices/<设备 id>/revoke`（JSON 正文 `{"reason":"手机遗失"}`）吊销。

### 8.5 时间

- 服务器时钟要准，建议开 NTP 时间同步。
- 手机开启自动时间。手机时间和服务器相差超过 5 分钟时，记录上会有警告。

## 9. 安全注意事项

摘自 `SECURITY.md`，并按代码补充了几处。

- **没有默认账号。** 第一个管理员用 `smartldar admin create` 创建。密码至少 8 位。不要把演示数据导入生产库。
- **HTTPS。** 服务端只提供 HTTP，可执行文件默认只监听 `127.0.0.1:18650`（Docker 镜像在容器内监听所有地址）。在可信网络以外访问时，放在带 TLS 的反向代理后面，把 `SMARTLDAR_PUBLIC_URL` 设成 `https://` 开头的对外地址，安全 Cookie 随之开启。测试网络以外，手机端只经 HTTPS 连接。
- **登录尝试。** 同一用户名连续 5 次登录失败锁定 15 分钟。没有按来源地址的限制，对公网开放时在代理上给 `/api/auth/login` 限流。
- **会话和 CSRF。** 网页会话用 HttpOnly、SameSite=Lax 的 Cookie，12 小时过期。用 Cookie 认证的修改类请求必须带 `X-SmartLDAR` 请求头；设了 `SMARTLDAR_PUBLIC_URL` 时，浏览器请求的 Origin 头还必须是这个地址。手机会话 30 天；每台终端登记 Ed25519 公钥，并对上传的检测记录签名。
- **API 令牌和 MCP。** 令牌拥有创建人的全部权限和数据范围。像密码一样保管，不用的令牌及时撤销。
- **审计日志。** 审计日志用哈希链串起来，`smartldar audit verify` 可以检查。它能发现事后对历史记录的改动，但代替不了数据库访问控制和备份。
- **AI。** 配置模型服务前 AI 功能是关闭的。开启后，含业务数据的提示会发给模型服务。用可信的服务，或自己部署模型。
- **标准包。** 标准包对服务器上所有单位生效，所以只有首个单位的管理员能安装或卸载，每次都记审计日志。未签名的包安装前核实来源。
- **性能分析。** `SMARTLDAR_PPROF` 默认关闭，只接受回环地址。
- **密钥。** 数据库密码、模型 API Key、API 令牌不要放进仓库或日志。用环境变量或 Docker Compose 的 `.env` 传入。
- **安全响应头。** 服务端对所有响应设置 CSP、`X-Frame-Options: DENY`、`X-Content-Type-Options: nosniff`；只有开了 `SMARTLDAR_SECURE_COOKIE` 才发 HSTS，纯 HTTP 的内网部署不会把浏览器锁在 HTTPS 上。
- **漏洞报告。** 按 `SECURITY.md` 里的渠道私下报告，不要公开提 issue。安全修复只进最新版本和默认分支，旧版本请升级。

## 10. 常见问题

**PDF 下载提示“未配置 LibreOffice”**

- Docker：`.env` 里 `WITH_PDF=1`，再 `docker compose up -d --build`。
- 直接运行：装 LibreOffice（Linux 另装中文字体），或用 `SMARTLDAR_SOFFICE` 指定 `soffice` 的完整路径。改完重启服务。

**PDF 很慢**

- Windows 服务器上每份约 50 秒是已知现象（见 3.6）。建议改用 Docker 部署，或先下载 Word 版。
- 转换一次只做一份，多人同时导出时排队。
- 经反向代理访问时，代理的读超时要大于等待时间（2.8 的 Nginx 示例设为 300 秒）。

**PDF 提示“PDF 转换失败”**

看服务日志里的 `pdf conversion failed`，后面有 LibreOffice 的输出。单份超过 3 分钟也会报这个错。中文显示成方块时，检查服务器是否装了中文字体。

**AI 按钮不可用，提示“AI 功能未启用”**

- `SMARTLDAR_AI_BASE_URL` 和 `SMARTLDAR_AI_MODEL` 要都设置；`SMARTLDAR_AI_ENABLED` 不能是 `0`。
- 改完要重启服务。确认启动日志里是 `ai=true`，或 `/api/health` 返回 `"ai":true`。

**AI 提示“模型调用失败”或“模型返回的内容无法解析”**

- 查最近的调用记录和错误原因：

```sql
SELECT at, feature, model, ok, error FROM ai_usage ORDER BY id DESC LIMIT 20;
```

- 常见原因：
  - `BASE_URL` 少了 `/v1` 或多了 `/chat/completions`（程序会自己加 `/chat/completions`）；
  - Docker 里用 `localhost` 指向宿主机上的模型服务；
  - 防火墙不通，或 API Key 错误；
  - 模型名和服务端部署的不一致；
  - 模型服务不支持工具调用，或识图模型不接受图片；
  - 超时：本地大模型慢时调大 `SMARTLDAR_AI_TIMEOUT_SECONDS`。

**AI 提示“本月 AI 用量已达预算上限”**

用量达到 `SMARTLDAR_AI_MONTHLY_TOKENS`。调大上限后重启，或等下个月自动恢复。用量在“系统 › 系统设置 › AI 网关”查看。

**启动失败：端口被占用**

- 直接运行时报 `error: listen tcp 127.0.0.1:18650: bind: ...`。查占用：Linux 用 `ss -ltnp | grep 18650`，Windows 用 `netstat -ano | findstr 18650`。也可以用 `SMARTLDAR_ADDR` 换端口。
- Docker 时改 `.env` 里的 `HTTP_PORT`（容器内端口不用改）。

**启动失败：`SMARTLDAR_DB_URL is not set`**

没有设数据库连接串。所有用数据库的子命令都要设。

**启动失败：`db: ...`**

连不上数据库。检查主机、端口、库名、用户名、密码，以及密码里的特殊字符是否按 URL 规则转义。Docker 部署时检查 `docker compose ps` 里 db 是否 healthy。

**用 `http://` 地址登录不进去**

`PUBLIC_URL` 是 `https://` 地址或设了 `SECURE_COOKIE=1` 时，登录 Cookie 只经 HTTPS 发送。改用 HTTPS 地址访问。

**登录或保存时提示“请求来源与服务器地址不符”**

浏览器里打开的地址和 `PUBLIC_URL` 不一致，比如用 IP 打开而 `PUBLIC_URL` 写的是域名，或者协议、端口不同。用 `PUBLIC_URL` 里的地址打开；或者把 `PUBLIC_URL` 改成实际使用的地址，重启服务。

**账号被锁**

同一用户名连续 5 次密码错误会锁 15 分钟，到时自动解锁。管理员也可以在“系统 › 账号与角色”里重置密码：系统生成临时密码并解除锁定，用户登录后必须改密码。

唯一的管理员忘了密码或被锁时，在服务器上运行 `smartldar admin reset-password -user 登录名`（Docker：`docker compose exec app smartldar admin reset-password -user admin`），用打印出来的临时密码登录，再改密码。

**标准包没有加载**

看启动日志里的 `standard pack not loaded`，或运行 `smartldar pack list` 看“not loaded”的原因。

**手机连不上服务器**

- 服务器地址带上 `http://` 或 `https://` 和端口。
- 可执行文件默认只监听 `127.0.0.1`，局域网直连要设 `SMARTLDAR_ADDR=0.0.0.0:18650`。
- 用手机浏览器打开 `<服务器地址>/api/health`，能看到 JSON 说明网络是通的。
- 能连上但提示登录失效时，重新登录；手机上未上传的数据不会丢。

**`restore` 报 `the database is not empty`**

恢复只能用空库。换一个新建的空库，或删掉现有库后重建（先确认现有库已不再需要）。

**`restore` 报 `the database already has a newer schema`**

这个库已经被新版本程序启动过（或运行过 `admin create`），结构比备份新。删库重建，不启动服务，直接 `restore`（见 7.3）。

## 11. 待确认

下列各项是写这份说明时代码或文档里没有定论、或与文档不一致的地方，需要核对后再定稿：

1. **硬件最低配置。** `docs/performance.md` 只有一台验收机器的数据，没有最低或推荐配置，也没有磁盘容量估算。
2. **推荐模型。** 代码和文档没有给出推荐的文本模型和识图模型（包括本地部署时 Qwen 的具体型号）。评测照片在 0.1.1 的 Releases 里（`eval-photos.zip`），可以用 `eval-marking` 自己比较。
3. **PostgreSQL 大版本升级。** Compose 固定用 `postgres:18-bookworm`。数据库大版本升级的做法没有文档；用 `smartldar backup`/`restore` 迁移时用的是二进制 `COPY`，跨 PostgreSQL 大版本是否可靠没有验证。
4. **多实例部署。** `docs/performance.md` 提到多实例时合规自查缓存的情况，但没有部署说明（如数据目录、外部包是否需要共享）。本文没有写多实例。
5. **未实测的配置示例。** `HTTP_PORT=127.0.0.1:18650` 的写法（Compose 端口语法，未在本项目实测）；Nginx 的 `client_max_body_size 64m`、`proxy_read_timeout 300s` 和登录限流参数是按代码里的上限推算的；systemd 单元文件和 cron 示例也未在本项目实测。
