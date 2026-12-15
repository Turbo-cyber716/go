# 本地开发

## 依赖
- Go 1.23+
- Node.js 20+
- MySQL 8+
- Android Studio（JDK 17）

## 初始化数据库
使用 MySQL 执行 `database/migrations/001_initial_schema.sql`，再依次执行 `database/migrations/002_device_pairing.sql` 和 `database/migrations/003_device_enrollment_codes.sql`。

## Go 服务（PowerShell）
```powershell
cd server
Copy-Item .env.example .env
$env:MYSQL_DSN="root:你的密码@tcp(127.0.0.1:3306)/tcl_remote_care?charset=utf8mb4&parseTime=True&loc=Local"
$env:JWT_SECRET="请替换为至少32字符的随机密钥"
$env:ADMIN_API_KEY="至少32字符的管理员随机密钥"
go mod tidy
go run ./cmd/server
```
健康检查：`http://localhost:8080/api/v1/health`。

## 设备一次性注册
服务端启动后，管理员创建一次性注册码：
```powershell
$env:ADMIN_API_KEY = "与 server/.env 中配置的密钥保持一致"
$headers = @{ Authorization = "Bearer $env:ADMIN_API_KEY" }
Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/v1/admin/device-enrollment-codes" -Headers $headers
```
返回的注册码有效期 30 分钟、只能注册一台电视。将其临时输入电视 App，注册成功后即被消费。生产环境必须使用 HTTPS；不要将注册码写进 APK 或提交到仓库。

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

## Windows 电视模拟器
```powershell
cd server
go run ./cmd/tv-simulator -url ws://127.0.0.1:8080/api/v1/ws -token <设备Token> -auto-approve-sessions
```
`-auto-approve-sessions` 仅供本地模拟器联调，真实电视不会自动批准。模拟器会记录遥控命令，不会控制真实电视。

另开一个 PowerShell 窗口执行端到端冒烟测试：
```powershell
.\\scripts\\test-control-session.ps1 -ApiBase http://localhost:8080
```
脚本会提示登录并选择设备，等待模拟器批准会话，发送一次 `enter` 指令，然后结束会话。也可以不使用模拟器自动批准参数，在真实电视上手动点击允许后完成测试。

## Android TV
使用 Android Studio 打开 tv-app，等待 Gradle Sync 后构建 app 模块。设备兼容性需要逐台测试。


## Windows 浏览器虚拟电视

启动 Go 服务、MySQL 并完成设备注册和配对后，使用 Windows Chrome/Edge 登录网页，在另一标签页打开 `http://localhost:3000/simulator`。输入测试设备 Token 连接，网页遥控端发起控制请求后，在模拟器页面手动批准，再主动点击“开始共享 Windows 屏幕”。最后回到设备管理页点击“连接电视画面”，验证视频接收。

浏览器通过设备 Token 换取 60 秒有效的一次性 WebSocket 凭证，不会将设备 Token 放进 WebSocket URL。详细步骤见 `docs/WINDOWS-SIMULATOR.md`。
