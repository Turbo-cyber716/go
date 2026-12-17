# API v1

所有请求使用 JSON；生产环境必须使用 HTTPS/WSS。用户 API 使用 `Authorization: Bearer <access_token>`，电视 WebSocket 使用设备独立 token。

## 账号

- POST `/api/v1/auth/register`：邮箱、密码（10–72 字节），返回 24 小时 access token。
- POST `/api/v1/auth/login`：登录。
- GET `/api/v1/auth/me`：当前用户。

## 电视注册与绑定

1. 管理员配置强随机 `ADMIN_API_KEY`，通过管理接口创建一次性注册码。
2. POST `/api/v1/admin/device-enrollment-codes`，Header：`Authorization: Bearer <ADMIN_API_KEY>`。注册码有效期 30 分钟、只能使用一次。
3. 电视 POST `/api/v1/tv/register`，通过 `X-Device-Enrollment-Code: <enrollment_code>` 提交注册码。服务端在事务中锁定并消费注册码，成功后返回独立设备 token。
4. POST `/api/v1/tv/pairing-code`：电视使用设备 token 生成 6 位、5 分钟有效配对码。
5. POST `/api/v1/devices/pair`：用户提交配对码绑定电视。
6. GET `/api/v1/devices`：列出当前账号已绑定设备。

注册码仅存 SHA-256 摘要；明文只在创建时返回一次。管理员密钥不得写入 APK 或提交到 Git。

## 控制会话

- POST `/api/v1/devices/{id}/sessions`：设备所属用户请求控制会话。电视端收到 `session.requested` 后必须由用户明确批准或拒绝。
- GET `/api/v1/devices/{id}/session`：查询最近一次控制会话。
- POST `/api/v1/sessions/{sessionID}/end`：所属用户主动结束会话。
- 授权请求 2 分钟未处理自动过期；批准后的活动会话最长 30 分钟。
- 遥控命令和 WebRTC 信令均要求当前会话处于 active 状态。会话结束、超时或设备断线后，服务端拒绝后续操作。

## 遥控命令

POST `/api/v1/devices/{id}/commands`

Header：`Authorization: Bearer <access_token>`

```json
{"command":"up"}
```

允许命令：`up`、`down`、`left`、`right`、`enter`、`back`、`home`、`volume_up`、`volume_down`、`mute`。设备收到并 ACK 时返回 HTTP 200；4 秒内未收到 ACK 时返回 HTTP 202（pending）；设备离线返回 409；非本人设备返回 404。固定命令白名单不接受任意 shell 或系统命令。

服务端向电视发送的 `remote.command` 消息包含 `command_id`、`session_id`、`command` 和 `created_at`。电视端必须校验消息中的 `session_id` 与本机当前批准的会话完全一致；旧会话或无会话的命令不执行，并返回不支持/未授权状态。该校验用于阻止会话切换期间迟到的遥控消息。

真实 Android TV 当前可执行返回、主页和媒体音量控制；方向键与确认键仍受系统/厂商权限限制。

## 设备 WebSocket

GET `/api/v1/ws`，设备使用独立 token 鉴权。服务端与设备通过 JSON 消息交换遥控命令、控制会话授权及 WebRTC 信令。设备断线后状态转为 offline；WebSocket 连接使用 Ping/Pong 保活。

## WebRTC 信令与 ICE 配置

信令接口必须绑定当前用户、设备和 active 控制会话；会话结束或超过 30 分钟后拒绝信令。

- POST `/api/v1/sessions/{sessionID}/signals`：网页端发送 `offer`、`ice-candidate`、`end`。
- GET `/api/v1/sessions/{sessionID}/signals?after=0`：网页端按递增 ID 拉取电视端 `answer`、`ice-candidate`、`end` 消息。
- 电视端复用已认证设备 WebSocket，接收 `webrtc.signal` 并回传信令。
- 单条 JSON payload 最大 256 KiB；信令消息超过 1 天会在后续写入时清理。
- GET `/api/v1/sessions/{sessionID}/ice-servers`：活动控制会话双方获取 ICE server 配置。网页端使用用户 Bearer token；电视端使用设备 Bearer token。只允许会话所属用户或对应电视设备访问。
- 默认返回 Google 公共 STUN。配置 `TURN_URLS` 与 `TURN_SHARED_SECRET` 后，服务端按请求者身份生成 coturn REST API HMAC-SHA1 临时凭证；长期 shared secret 不会下发给浏览器或 APK。
- `TURN_CREDENTIAL_TTL` 默认 35 分钟，覆盖最长 30 分钟控制会话；响应设置 `Cache-Control: no-store`。
- 浏览器与 Android TV 均从该接口获取动态 ICE 配置。实际使用 P2P 还是 TURN relay 由 ICE 候选协商结果决定。

Android TV 通过用户主动确认的 MediaProjection 授权启动前台采集服务，并创建 WebRTC 视频轨道。网页端创建接收端 PeerConnection，双方通过 SDP/ICE 信令协商。当前实现已通过 CI 编译，但尚未完成真实电视端到端验证。

## Windows 浏览器虚拟电视凭证

- POST `/api/v1/tv/simulator-ticket`：携带设备 Bearer Token，签发一次性 WebSocket 连接凭证。
- 凭证有效期 60 秒，只能成功使用一次。
- 浏览器通过 `GET /api/v1/ws?ticket=...` 建立设备连接；原始设备 Token 不会放入 WebSocket URL。
- 凭证摘要仅保存在当前 Go 进程内存中。当前单实例部署支持该方式；多实例部署前必须迁移到共享 Redis 或数据库原子消费。

## 安全边界

- 屏幕采集必须由电视端用户主动授权，不能静默绕过 Android MediaProjection。
- Android 系统或用户撤销 MediaProjection 后，采集服务应停止并释放资源。
- 不绕过 DRM；受保护内容可能显示黑屏。
- 自动化构建成功不代表真实电视兼容性、远程输入权限或公网网络穿透已验证。
