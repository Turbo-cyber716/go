# TCL Remote Care

跨网络 Android TV 远程协助与遥控系统。

## 技术架构

- Web：Vue 3 + Nuxt 4
- 服务端：Go（API、WebSocket、WebRTC 信令）
- TV 客户端：Kotlin Android APK
- 数据库：MySQL
- 实时画面：WebRTC P2P

生产环境由 Go 托管 Nuxt 静态构建产物。第一阶段暂不部署 TURN，先验证直连能力，必要时再增加 TURN。

## 核心约束

- 电视启动后连接云端并上报在线状态。
- 仅在用户主动打开控制页面并获得电视端授权后启动屏幕采集。
- 会话结束后停止屏幕采集。
- 遥控范围：方向键、确认、返回、主页、音量加减、静音。
- Android 屏幕采集、后台运行和输入控制受系统及厂商权限限制，必须逐机验证；不绕过 DRM 或系统授权。

## 目录规划

```text
server/       Go API、认证、设备管理、WebSocket、会话与信令
web/          Nuxt 4 管理端与遥控页面
tv-app/       Kotlin Android TV APK
database/     MySQL migrations
docs/         架构、协议、安全与测试文档
deploy/       部署配置
```

当前处于项目初始化阶段，后续按 Go 服务、数据库、Web 管理端、Android TV 客户端的顺序实现。
