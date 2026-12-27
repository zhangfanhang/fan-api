# 安装、运行和部署

从仓库根目录运行以下命令。选择一种方式即可。

```sh
git clone https://github.com/zhangfanhang/fan-api.git
cd fan-api
```

## 方式一 · Windows 快速体验

准备 PowerShell 7.2+、Go 1.26+、Node.js 24 LTS（含 npm）、PostgreSQL 18。把 PostgreSQL 的 bin 目录加入 PATH，确保包含服务端程序 initdb 和 pg_ctl。无需关闭已有的 PostgreSQL 服务。

```powershell
Get-Command go, node, npm.cmd, psql, initdb, pg_ctl
pwsh -NoProfile -File scripts/Start-Demo.ps1
```

第一次会安装前端依赖并编译。打开 [localhost 控制台](http://127.0.0.1:8080)，输入终端临时生成的 ADMIN_KEY。脚本使用独立的 `.local/postgres` 数据目录，端口 55432，只开启 demo。按 Ctrl+C 停止服务，数据和调用 Key 保留，下次启动管理员密钥会更换。不要分享含密钥的终端截图或 .local 目录。

```powershell
# 端口冲突可换两个不同的端口
pwsh -NoProfile -File scripts/Start-Demo.ps1 -Port 8081 -DatabasePort 55433
# 修改前端源码后强制重建
pwsh -NoProfile -File scripts/Start-Demo.ps1 -Rebuild
# 检查启动和管理接口后自动关闭
pwsh -NoProfile -File scripts/Start-Demo.ps1 -Check
```

如上次终端强制关闭，先用 `pg_ctl -D .local/postgres status` 检查。确认是本项目独立实例后，执行 `pg_ctl -D .local/postgres -m fast -w stop`，再启动脚本。不要删除 postmaster.pid 来强制启动。

## 方式二 · Docker Compose

需要 Docker Engine 和 Compose v2。使用 `cp .env.example .env`（PowerShell 使用 `Copy-Item .env.example .env`），在本地编辑 .env。为 POSTGRES_PASSWORD、ADMIN_KEY 分别生成独立的随机十六进制字符串，例如运行两次 `openssl rand -hex 32`。保持 OPENAI_API_KEY 为空即可离线模拟。首次构建仍需联网拉取镜像和依赖。

```sh
docker compose up -d --build
docker compose ps
docker compose logs --tail=40 gateway
curl http://127.0.0.1:8080/healthz
docker compose exec db psql -U fan -d fan_api
```

健康检查应返回 `{"status":"ok"}`。数据库只在 Compose 内网可达。执行 `docker compose down` 停止，保留数据卷。已有卷中的密码不会随 .env 自动更改。修改模型配置或环境变量后用 `docker compose up -d --force-recreate gateway`。

## 方式三 · 使用自己的 PostgreSQL 开发

先用具备建库权限的用户进入 psql。下面的角色和数据库只需创建一次。生产环境使用独立账号和 TLS。

```sql
CREATE ROLE fan LOGIN;
\password fan
CREATE DATABASE fan_api OWNER fan;
\q
```

在 PowerShell 7 中设置当前会话的环境变量。密码由你交互输入，连接串中的特殊字符会自动编码。手动启动时 Go 不自动加载 .env。

```powershell
$pw = Read-Host "fan database password" -MaskInput
$env:DATABASE_URL = "postgres://fan:$([uri]::EscapeDataString($pw))@127.0.0.1:5432/fan_api?sslmode=disable"
$env:ADMIN_KEY = Read-Host "ADMIN_KEY (at least 16 bytes)" -MaskInput
npm.cmd --prefix web ci
npm.cmd --prefix web run build
go run .
```

在 macOS / Linux 上用 `export DATABASE_URL=...` 和 `export ADMIN_KEY=...` 设置变量，命令中的 npm.cmd 改成 npm。GORM 启动时创建或迁移 keys、calls 两张表。请用独立数据库，避免和现有同名业务表冲突。

开发前端时保留 Go 进程，另开终端运行 `npm --prefix web run dev`。打开 Vite 输出的地址，/admin、/v1 和 /healthz 由 Vite 代理到 127.0.0.1:8080。修改 Go 端口时同步改 [vite.config.ts](../web/vite.config.ts)。只调 API 可以跳过前端构建，根页面这时会返回 404。

## Kubernetes 本地实验

[模板](../deploy/kubernetes.yaml)使用一个副本和 ClusterIP。准备一个能从集群内连接的 PostgreSQL，并用环境变量设置好 ADMIN_KEY、DATABASE_URL。数据库地址不能填宿主机的 127.0.0.1。以下 Bash 示例用 kind，先确认当前 kubectl 上下文是测试集群。

```sh
kubectl config current-context
docker build -t fan-api:local .
kind load docker-image fan-api:local
kubectl create secret generic fan-api-env \
  --from-literal=ADMIN_KEY="$ADMIN_KEY" --from-literal=DATABASE_URL="$DATABASE_URL"
kubectl apply -f deploy/kubernetes.yaml
kubectl rollout status deployment/fan-api
kubectl port-forward svc/fan-api 8080:8080
```

另开终端请求 /healthz，再登录。上面的命令适合个人测试机，命令行参数可能被本机其他用户查看。正式环境使用密钥管理服务，使用版本化镜像、受控数据库迁移、专用命名空间、资源限制和 HTTPS 入口。模板没有创建外部数据库、域名或公网入口。

[下一步 · 发送请求](console.md) · [手册首页](README.md)
