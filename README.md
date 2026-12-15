# TCL Remote Care

跨网络 Android TV 远程协助与遥控系统。

## 技术架构

- Web：Vue 3 + Nuxt 4
- 服务端：Go（API、设备 WebSocket、遥控命令、授权会话与 WebRTC 信令）
- TV 客户端：Kotlin Android APK
- 数据库：MySQL
- 实时画面：Android MediaProjection + WebRTC P2P（默认 STUN）

Nuxt 生产构建产物由 Go 同进程托管；仓库提供 Dockerfile、Docker Compose 和部署说明。默认使用 STUN；可选 coturn TURN 中继通过短时 HMAC 凭证接入，不需要时无需额外部署。

## 当前功能

- 电视端通过一次性注册码完成设备注册，并安全保存独立设备凭证。
- 网页端注册/登录、设备配对、多设备管理和在线状态查看。
- 远程控制必须由网页发起请求，并由电视端用户明确批准。
- 设备 WebSocket 双向通信、遥控命令 ACK 和会话失效控制。
- Android TV 在用户明确批准 MediaProjection 系统授权后，通过前台服务采集屏幕并创建 WebRTC 视频轨道。
- 网页端可发起 WebRTC Offer，完成 SDP/ICE 信令交换并接收电视视频轨道。
- Windows 浏览器虚拟电视：可使用一次性 WebSocket 凭证模拟电视端授权，并通过浏览器屏幕共享测试实时视频链路。
- PowerShell 一键注册 Windows 虚拟设备，无需先拥有 Android TV 硬件。
- Windows Go 命令行模拟器和 PowerShell 控制会话冒烟测试。
- Playwright + Chromium 自动验证浏览器 WebRTC 本地视频轨道、SDP/ICE 协商和资源释放。

## 重要限制

- 浏览器 WebRTC 本地回环已有 Playwright 自动化冒烟测试；完整网页—Go 服务—电视虚拟端集成测试及真实 Android TV 端到端验证尚未完成。
- TURN 凭证接口、Android TV 与浏览器动态 ICE 配置均已接入；实际 TURN 中继仍需部署 coturn 并开放对应端口。未配置 TURN 时仍使用 STUN。
- Windows 浏览器虚拟电视验证的是浏览器屏幕共享和 WebRTC 链路，不等于 Android MediaProjection 已在各品牌电视上兼容。
- 当前 Android 端实际执行：返回、主页、媒体音量加减与静音；方向键和确认键仍未获得通用系统级注入实现。
- Android 后台运行、输入控制、屏幕采集和编码性能受系统及厂商限制，必须逐机验证；不绕过 DRM 或系统授权。
- 自动化构建成功不代表 APK 已通过真实电视测试。

## 开发与部署

- 本地开发：docs/DEVELOPMENT.md
- Windows 虚拟电视：docs/WINDOWS-SIMULATOR.md，浏览器入口为 /simulator
- API 说明：docs/API.md
- 电视端说明：docs/TV-APP.md
- 生产部署：docs/DEPLOYMENT.md
- 开发路线图：docs/ROADMAP.md
