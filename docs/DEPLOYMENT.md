# 部署指南

当前部署目标是一个 Go 应用容器加一个 MySQL 容器。Nuxt 在 Docker 构建阶段生成静态文件，最终由 Go 同进程托管；生产环境不需要单独运行 Node/Nuxt 服务。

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
- `TURN_URLS` 与 `TURN_SHARED_SECRET`：可选，配置 coturn 的 TURN 地址和至少 32 字符的 REST shared secret；两者必须同时设置。`TURN_CREDENTIAL_TTL` 默认 35 分钟，允许 1 分钟至 1 小时。

可在 PowerShell 生成 32 字节随机十六进制密钥：

```powershell
$bytes = New-Object byte[] 32
$rng = [Security.Cryptography.RandomNumberGenerator]::Create()
$rng.GetBytes($bytes)
[BitConverter]::ToString($bytes).Replace('-', '').ToLower()
```

分别生成 JWT_SECRET 和 ADMIN_API_KEY，不要共用同一个值，也不要提交 `.env`。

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

反向代理示意：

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

## 6. 可选 TURN 中继

当前默认仅使用 STUN。若需要提高运营商 NAT、企业网络或 UDP 受限环境下的连通率，可在独立公网主机部署 coturn，并启用 TURN REST API（`use-auth-secret` / `static-auth-secret`）。Go 服务端不保存或下发长期静态凭证，而是在已授权控制会话内按需生成短时 HMAC-SHA1 凭证；TURN 临时凭证默认有效 35 分钟（可通过 `TURN_CREDENTIAL_TTL` 调整，范围 1 分钟至 1 小时）。

示例环境变量（替换为真实域名和高强度随机密钥）：

```dotenv
TURN_URLS=turn:turn.example.com:3478?transport=udp,turn:turn.example.com:3478?transport=tcp,turns:turn.example.com:5349?transport=tcp
TURN_SHARED_SECRET=replace-with-at-least-32-random-characters
TURN_CREDENTIAL_TTL=35m
```

防火墙需开放 coturn 配置的监听端口及 relay UDP 端口范围。若 coturn 位于 NAT 后方，必须正确配置公网/内网映射和 external-ip。不要把 coturn 长期 shared secret 写入前端、APK 或提交到 Git。TURN 会增加带宽和流量费用；先 STUN 直连，必要时再由 ICE 自动选择 relay candidate。浏览器与 Android TV 均已在活动控制会话内调用 ICE 配置接口；服务端按请求者身份生成临时 TURN 凭证。连接后可通过 WebRTC 统计信息识别当前使用 P2P 直连还是 TURN relay。是否实际走 TURN 仍取决于 coturn 可达性、网络 NAT 和 ICE 候选协商。

## 7. 更新与备份

```bash
docker compose pull
docker compose up -d --build
```

备份 MySQL 前先确认备份文件存储在安全位置。示例：

```bash
docker compose exec db sh -c 'mysqldump -uroot -p"$MYSQL_ROOT_PASSWORD" tcl_remote_care' > tcl_remote_care.sql
```

数据库恢复前先备份当前数据，并在维护窗口操作。不要删除 `mysql_data` 卷来执行普通版本更新。

## 当前交付边界

- Go + Nuxt 静态站点同进程托管与 Docker Compose 部署文件已加入仓库，仍需在目标 VPS 上做首次部署验证。
- 当前已实现账号、设备注册/配对、授权控制会话和基础遥控命令链路。
- Android 屏幕采集、MediaProjection、WebRTC 视频传输及动态 TURN ICE 配置已接入代码；仍需真实电视与真实 coturn 环境验证采集性能、视频链路和网络穿透。
- 模拟器的自动批准只用于本地联调，不能替代真实电视端授权测试。
