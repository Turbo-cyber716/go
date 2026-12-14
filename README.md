# TCL Remote Care

跨网络 Android TV 远程协助与遥控系统。

## 技术架构
- Web：Vue 3 + Nuxt 4
- 服务端：Go（API、WebSocket、WebRTC 信令）
- TV 客户端：Kotlin Android APK
- 数据库：MySQL
- 实时画面：WebRTC P2P

Nuxt 生产构建产物由 Go 托管。第一阶段不部署 TURN，先验证 P2P 直连，必要时再增加 TURN。

## 核心约束
- 电视启动后连接云端并上报在线状态。
- 只有用户主动发起控制会话并获得电视端授权后才启动屏幕采集。
- 会话结束后停止采集。
- 遥控范围：方向键、确认、返回、主页、音量加减、静音。
- Android 输入控制、后台运行和屏幕采集受系统及厂商权限限制，必须逐机验证；不绕过 DRM 或系统授权。

详见 docs/DEVELOPMENT.md。