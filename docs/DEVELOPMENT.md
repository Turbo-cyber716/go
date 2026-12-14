# 本地开发

## 依赖
- Go 1.23+
- Node.js 20+
- MySQL 8+
- Android Studio（JDK 17）

## 初始化数据库
使用 MySQL 执行 `database/migrations/001_initial_schema.sql`，再执行 `database/migrations/002_device_pairing.sql`。

## Go 服务（PowerShell）
```powershell
cd server
Copy-Item .env.example .env
$env:MYSQL_DSN="root:你的密码@tcp(127.0.0.1:3306)/tcl_remote_care?charset=utf8mb4&parseTime=True&loc=Local"
$env:JWT_SECRET="请替换为至少32字符的随机密钥"
$env:DEVICE_BOOTSTRAP_TOKEN="仅开发联调用的随机引导令牌"
go mod tidy
go run ./cmd/server
```
健康检查：`http://localhost:8080/api/v1/health`。

## 账号 API
- `POST /api/v1/auth/register`：邮箱注册，密码至少 10 个字符。
- `POST /api/v1/auth/login`：登录并返回 24 小时 Bearer Token。
- `GET /api/v1/auth/me`：携带 Bearer Token 获取当前账号。

注册和登录依赖 MySQL。JWT_SECRET 必须至少 32 个字符；不要提交真实密钥、数据库密码或设备令牌。

## Web
```powershell
cd web
npm install
npm run dev
```
开发地址：http://localhost:3000。

## Android TV
使用 Android Studio 打开 tv-app，等待 Gradle Sync 后构建 app 模块。设备兼容性需要逐台测试。
