# TCL Remote Care

跨网络 Android TV 远程协助与遥控系统。

## 技术架构
- Web：Vue 3 + Nuxt 4
- 服务端：Go（API、设备 WebSocket、遥控命令与授权会话）
- TV 客户端：Kotlin Android APK
- 数据库：MySQL
- 实时画面：WebRTC P2P（后续阶段，当前尚未实现）

Nuxt 生产构建产物由 Go 同进程托管；仓库提供 Dockerfile、Docker Compose 和部署说明。当前尚未接入 WebRTC 视频流，TURN 留待实时画面阶段。

## 核心约束
- 电视启动后连接云端并上报在线状态。
- 远程遥控必须由网页发起请求，并由电视端用户明确批准；当前已实现授权会话与命令门禁。
- 屏幕采集、MediaProjection 与 WebRTC 视频传输尚未实现，后续必须增加独立系统授权。
- 控制会话在用户结束、电视断线或最长 30 分钟后失效。
- 当前 Android 端实际执行：返回、主页、媒体音量加减与静音；方向键和确认键仍未获得通用系统级注入实现。Windows 模拟器可以接收完整命令集，但不代表真实电视可执行。
- Android 输入控制、后台运行和屏幕采集受系统及厂商权限限制，必须逐机验证；不绕过 DRM 或系统授权。

本地开发见 `docs/DEVELOPMENT.md`，生产部署见 `docs/DEPLOYMENT.md`。