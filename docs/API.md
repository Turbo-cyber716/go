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

## 电视设备注册（开发引导）
POST /api/v1/tv/register
Header: Authorization: Bearer <DEVICE_BOOTSTRAP_TOKEN>
```json
{"device_uuid":"stable-installation-uuid","device_name":"Living Room TV","manufacturer":"TCL","model":"Android TV","android_version":"12","app_version":"0.1.0"}
```
成功返回一次性设备凭证。设备端必须安全保存 device_token，不得写入日志或明文同步。

## 电视生成配对码
POST /api/v1/tv/pairing-code
Header: Authorization: Bearer <device_token>
返回 6 位一次性配对码，有效期 5 分钟。

## 网页绑定设备
POST /api/v1/devices/pair
Header: Authorization: Bearer <access_token>
```json
{"code":"123456"}
```
配对码只能成功消费一次。

## 当前账号的设备列表
GET /api/v1/devices
Header: Authorization: Bearer <access_token>

## 设备在线连接
GET /api/v1/ws
Header: Authorization: Bearer <device_token>
设备通过 WSS 保持连接，服务端根据连接生命周期更新在线状态和最后心跳时间。

注意：电视注册目前使用服务端引导令牌，仅供开发联调。正式发布前必须替换为安全的设备首次注册/配对引导机制；不能将全局引导令牌硬编码到公开 APK 中。
