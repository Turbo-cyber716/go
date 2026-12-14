# API v1（阶段二）

所有请求使用 JSON；生产环境必须使用 HTTPS/WSS。

## 注册
POST /api/v1/auth/register
```json
{"email":"user@example.com","password":"at-least-10-characters"}
```
成功返回 24 小时 Bearer access token。邮箱唯一；密码长度 10–72 字节，使用 bcrypt 哈希。

## 登录
POST /api/v1/auth/login
请求体与注册相同。凭据错误统一返回 401。

## 当前用户
GET /api/v1/auth/me
Header: Authorization: Bearer <access_token>

## 健康检查
GET /api/v1/health

## 设备 WebSocket（开发引导）
GET /api/v1/ws
当前仍使用 DEVICE_BOOTSTRAP_TOKEN，仅用于开发联调；正式设备连接必须迁移为设备独立凭证，不能将共享引导令牌打包进 APK。
