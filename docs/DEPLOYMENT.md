# 部署指南

当前部署目标是一个 Go 应用容器加一个 MySQL 容器。Nuxt 在 Docker 构建阶段生成静态文件，最终由 Go 同进程托管；生产环境不需要单独运行 Node/Nuxt 服务。TURN 是可选的独立 coturn 服务，不启用时系统仍可使用 STUN。

## 1. 准备

- Linux VPS 或支持 Docker Compose 的主机
- Docker Engine 与 Docker Compose v2
- 一个已解析到服务器的域名
- 反向代理（推荐 Caddy 或 Nginx）负责 HTTPS/WSS

## 2. 配置环境变量

在仓库根目录复制示例配置：

```bash
cp .env.production.example .env
```

编辑 `.env`，至少替换以下值：

- `DB_PASSWORD`：MySQL 应用账号密码，建议只使用字母和数字，避免 DSN 特殊字符转义问题。
- `MYSQL_ROOT_PASSWORD`：MySQL root 密码。
- `JWT_SECRET`：至少 32 字符的随机密钥。
- `ADMIN_API_KEY`：至少 32 字符的随机管理员密钥。
- `ALLOWED_ORIGINS`：设置实际访问网站的完整 Origin，例如 `https://remote.example.com`，不要添加路径尾斜杠。
- `HTTP_PORT`：默认 8080；若由反向代理转发，可保持默认。
- `TURN_URLS`、`TURN_SHARED_SECRET`：可选，配置 coturn TURN URI 和至少 32 字符的 REST shared secret。两者必须同时设置。
- `TURN_CREDENTIAL_TTL`：TURN 临时凭证有效期，默认 35 分钟，允许 1 分钟至 1 小时；建议保持默认值，覆盖最长 30 分钟的控制会话。

可在 PowerShell 生成 32 字节随机十六进制密钥：

```powershell
$bytes = New-Object byte[] 32
$rng = [Security.Cryptography.RandomNumberGenerator]::Create()
$rng.GetBytes($bytes)
[BitConverter]::ToString($bytes).Replace('-', '').ToLower()
```

分别生成 JWT_SECRET、ADMIN_API_KEY 和 TURN_SHARED_SECRET，不要共用同一个值，也不要提交 `.env`。

## 3. 启动

```bash
docker compose up -d --build
docker compose ps
docker compose logs -f app
```

应用健康检查：

```bash
curl http://127.0.0.1:8080/api/v1/health
```

第一次启动时，MySQL 会在空数据卷中按文件名顺序自动执行 `database/migrations/` 下的 SQL。已有 MySQL 数据卷不会重复执行初始化脚本；升级时需要按版本手动执行新增迁移。

## 4. 配置 HTTPS/WSS

不要直接将 8080 端口暴露给公网作为最终生产入口。使用 Caddy/Nginx 将 HTTPS 域名反向代理到 `127.0.0.1:8080`，并启用 WebSocket Upgrade。电视 App 和浏览器生产环境统一使用 HTTPS/WSS。

```text
Internet
   │ HTTPS / WSS
   ▼
Caddy / Nginx :443
   │ HTTP / WebSocket
   ▼
Go app :8080 ─── MySQL (private Docker network)
```

## 5. 创建电视注册码

服务端启动后，通过管理员 API 创建一次性注册码。该注册码 30 分钟有效、只能使用一次：

```bash
curl -X POST https://remote.example.com/api/v1/admin/device-enrollment-codes \
  -H 'Authorization: Bearer <ADMIN_API_KEY>'
```

把响应中的 `enrollment_code` 临时输入电视 App 完成注册。电视成功注册后会获得独立设备 token；不要把管理员密钥或注册码写进 APK。

## 6. 可选 coturn TURN 中继

默认配置只返回 Google 公共 STUN。若需要提高运营商 NAT、企业网络或 UDP 受限环境下的连通率，可在独立公网主机部署 coturn，并启用 TURN REST API（`use-auth-secret` / `static-auth-secret`）。

Go 服务端在已授权控制会话内按请求者身份生成 coturn REST API 兼容的短时 HMAC-SHA1 凭证。长期 shared secret 只保存在 Go 服务端，不会下发到浏览器或 APK。浏览器与 Android TV 都会调用会话 ICE 配置接口获取 STUN/TURN 列表和临时凭证。

示例环境变量（替换为真实域名和高强度随机密钥）：

```dotenv
TURN_URLS=turn:turn.example.com:3478?transport=udp,turn:turn.example.com:3478?transport=tcp,turns:turn.example.com:5349?transport=tcp
TURN_SHARED_SECRET=replace-with-at-least-32-random-characters
TURN_CREDENTIAL_TTL=35m
```

TURN URL 必须是有效的 `turn:` 或 `turns:` URI，包含主机和有效端口；可选传输参数仅支持 `udp` 或 `tcp`。多个 URI 使用逗号分隔。coturn 的 `static-auth-secret` 必须与 Go 服务的 `TURN_SHARED_SECRET` 完全一致。

仓库提供配置模板：`docs/coturn/turnserver.conf.example`。复制到 coturn 主机的 `/etc/turnserver.conf` 后，替换 realm、server-name、TLS 证书路径和 shared secret。模板中的 `static-auth-secret` 必须与 Go 服务 `TURN_SHARED_SECRET` 完全一致；不要把真实配置文件或私钥提交到 Git。

coturn 配置要点：

- 开启 `use-auth-secret` 与 `static-auth-secret`，并设置 realm。
- 开放 TURN 监听端口（示例 UDP/TCP 3478、TLS 5349）。
- 配置 relay UDP 端口范围，并在防火墙放行该范围。
- 若 coturn 位于 NAT 后方，正确配置公网/内网映射和 `external-ip`。
- 生产环境建议同时提供 UDP 与 TCP/TLS 入口，以适应受限网络；TLS 证书和域名需正确配置。
- TURN 会消耗服务器带宽并产生流量费用；只有 ICE 协商选中 relay candidate 时媒体才会经过 TURN。

35 分钟凭证 TTL 覆盖当前最长 30 分钟控制会话。若未来调整会话最长时长，应同步调整凭证 TTL，并保证 coturn 的用户凭证过期时间策略与服务端一致。TURN 凭证接口仅允许当前活动控制会话所属用户或对应电视设备调用。

## 7. 更新与备份

```bash
docker compose up -d --build
```

备份 MySQL 前先确认备份文件存储在安全位置。示例：

```bash
docker compose exec db sh -c 'mysqldump -uroot -p"$MYSQL_ROOT_PASSWORD" tcl_remote_care' > tcl_remote_care.sql
```

数据库恢复前先备份当前数据，并在维护窗口操作。不要删除 `mysql_data` 卷来执行普通版本更新。

## 当前交付边界

- Go + Nuxt 静态站点同进程托管与 Docker Compose 部署文件已加入仓库，仍需在目标 VPS 上做首次部署验证。
- 账号、设备注册/配对、控制会话授权、遥控命令 ACK、WebRTC 信令与媒体采集代码已接入。
- Android MediaProjection 必须由电视端用户主动确认；服务停止或系统撤销授权后会释放采集和 WebRTC 资源。
- Windows 浏览器虚拟电视可在没有实体电视的情况下验证浏览器屏幕共享、信令和 ICE 协商链路。
- 自动化构建成功不等于真实电视端到端验证成功。电视厂商兼容性、系统录屏授权、编码性能、方向键/确认键执行和真实网络穿透仍需逐型号验证。
- 不绕过 Android 系统授权或 DRM；DRM 内容可能无法采集。
