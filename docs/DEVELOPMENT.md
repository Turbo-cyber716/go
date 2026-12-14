# 本地开发

## 依赖
- Go 1.23+
- Node.js 20+
- MySQL 8+
- Android Studio（JDK 17）

## Go 服务（PowerShell）
```powershell
cd server
Copy-Item .env.example .env
go mod tidy
$env:HTTP_ADDR=":8080"
go run ./cmd/server
```
健康检查：`http://localhost:8080/api/v1/health`。启用数据库前先创建 MySQL 数据库并配置 MYSQL_DSN。不要提交真实密码或设备令牌。

## Web
```powershell
cd web
npm install
npm run dev
```
开发地址：http://localhost:3000。

## Android TV
使用 Android Studio 打开 tv-app，等待 Gradle Sync 后构建 app 模块。设备兼容性需要逐台测试。
