# API v1

所有请求使用 JSON；生产环境必须使用 HTTPS/WSS。用户 API 使用 `Authorization: Bearer <access_token>`，电视 WebSocket 使用设备独立 token。

## 账号
- POST `/api/v1/auth/register`：邮箱、密码（10–72 字节），返回 24 小时 access token。
- POST `/api/v1/auth/login`：登录。
- GET `/api/v1/auth/me`：当前用户。

## 电视注册与绑定

1. 管理员在服务端配置强随机 `ADMIN_API_KEY`（建议至少 32 字节），通过管理接口创建一次性注册码。
2. POST `/api/v1/admin/device-enrollment-codes`，Header：`Authorization: Bearer <ADMIN_API_KEY>`。返回的注册码有效期 30 分钟、只能使用一次。
3. 电视 POST `/api/v1/tv/register`，通过 `X-Device-Enrollment-Code: <enrollment_code>` 提交注册码。服务端在事务中锁定并消费注册码，成功后返回独立设备 token。
4. POST `/api/v1/tv/pairing-code`：电视使用设备 token 生成 6 位、5 分钟有效配对码。
5. POST `/api/v1/devices/pair`：用户提交配对码绑定电视。
6. GET `/api/v1/devices`：列出当前账号已绑定设备。

注册码仅存 SHA-256 摘要；明文只在创建时返回一次。管理员 API 必须仅经 HTTPS 调用。旧版 `DEVICE_BOOTSTRAP_TOKEN` 注册方式已移除。

## 遥控命令
POST `/api/v1/devices/{id}/commands`
Header: `Authorization: Bearer <access_token>`
Body:
```json
{"command":"up"}
```
允许命令：`up`、`down`、`left`、`right`、`enter`、`back`、`home`、`volume_up`、`volume_down`、`mute`。
设备收到并 ACK 时返回 HTTP 200，包含 command_id 和设备执行状态（executed 或 unsupported_or_permission_disabled）；4 秒内未收到 ACK 时返回 HTTP 202，状态为 pending；设备离线返回 409；非本人设备返回 404。服务端只接受固定命令白名单，不接受任意 shell、文本注入或系统命令。

## 设备 WebSocket
GET `/api/v1/ws`，Header: `Authorization: Bearer <device_token>`。
服务端向设备发送：
```json
{"type":"remote.command","command_id":"...","command":"up","created_at":"..."}
```
设备应回传：
```json
{"type":"command.ack","command_id":"...","status":"executed"}
```
连接保持使用服务端 Ping/Pong；设备断线后状态转为 offline。服务端会将 ACK 与等待中的 HTTP 命令请求关联，并将设备执行结果返回网页端。

## 安全与当前限制
电视注册已改为管理员签发的一次性注册码；管理员 API 密钥必须安全保管，建议后续增加管理后台、审计和速率限制。遥控命令链当前属于开发联调能力，正式远程控制前还需加入电视端明确授权的控制会话、审计与撤销机制。屏幕采集必须由电视端用户主动授权，不能静默绕过 Android MediaProjection。
