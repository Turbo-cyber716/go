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


## WebRTC 信令与媒体传输（开发实现已接入，真实电视联调待验证）

信令接口必须绑定当前用户、设备和 active 控制会话；会话结束或超过 30 分钟后拒绝信令。

- POST `/api/v1/sessions/{sessionID}/signals`：网页端发送信令。Header 使用用户 Bearer token。Body 示例：
  ```json
  {"type":"offer","payload":{"type":"offer","sdp":"..."}}
  ```
  网页端允许 `offer`、`ice-candidate`、`end`。
- GET `/api/v1/sessions/{sessionID}/signals?after=0`：网页端按递增 ID 拉取电视端 `answer`、`ice-candidate`、`end` 消息。
- 电视端复用已认证设备 WebSocket，接收 `webrtc.signal` 并回传同类型事件；电视端只允许 `answer`、`ice-candidate`、`end`。
- 单条 JSON payload 最大 256 KiB；消息只允许 JSON 对象；信令消息超过 1 天会在后续写入时清理。
- 服务端会校验 session 的 user_id、device_id、active 状态及 30 分钟授权窗口。

当前代码已在网页端创建接收视频的 RTCPeerConnection，在 Android TV 前台服务中使用 WebRTC ScreenCapturerAndroid 生成视频轨道，并完成 offer/answer、ICE candidate 信令交换。

- GET `/api/v1/sessions/{sessionID}/ice-servers`：活动控制会话双方获取 ICE server 配置。网页端使用用户 Bearer token；电视端使用设备 Bearer token。服务端只允许会话所属用户或绑定设备访问。
- 默认返回 Google 公共 STUN。配置 `TURN_URLS` 与 `TURN_SHARED_SECRET` 后，服务端按请求者身份生成 coturn REST API HMAC-SHA1 临时凭证；长期 shared secret 不会下发给浏览器或 APK。
- `TURN_CREDENTIAL_TTL` 默认 35 分钟，覆盖最长 30 分钟控制会话；成功响应使用 `Cache-Control: no-store`。
- 浏览器与 Android TV 均从该接口获取 ICE 配置，并在 ICE 建立后尝试显示当前使用 P2P 直连还是 TURN relay。
- TURN 服务需自行部署 coturn 并开放监听及 relay 端口；未配置时系统仍只使用 STUN。实际是否走 TURN 取决于网络环境和候选协商结果。

GitHub Actions 只能验证编译，尚未用真实电视验证系统录屏授权、编码性能、画面显示、网络穿透和不同厂商兼容性，因此当前属于已实现待实机验证，不承诺所有网络都能连接。


## Windows 浏览器虚拟电视凭证

- `POST /api/v1/tv/simulator-ticket`：携带设备 Bearer Token，签发一次性 WebSocket 连接凭证。
- 返回 `websocket_ticket`，有效期 60 秒，只能成功使用一次。
- 浏览器通过 `GET /api/v1/ws?ticket=...` 建立设备连接；原始设备 Token 不会放入 WebSocket URL。
- 凭证摘要仅保存在当前 Go 进程内存中。当前单体部署支持该方式；多实例部署前必须将票据存储改为共享的 Redis 或数据库原子消费机制。
