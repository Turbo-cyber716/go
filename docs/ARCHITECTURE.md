# 系统架构

- Go：统一 API、WebSocket 设备连接、会话管理和 WebRTC 信令。
- Nuxt 4：管理端和遥控 H5，生产构建产物由 Go 托管。
- Android TV：Kotlin 原生 APK，负责设备注册、在线心跳、控制适配和按需屏幕采集。
- MySQL：用户、设备、绑定关系和控制会话数据。

设备通过 WSS 主动连接 Go 服务，不要求家庭路由器开放入站端口。浏览器与电视优先通过 WebRTC P2P 传输视频；Go 只交换信令。第一阶段不部署 TURN。

设备上线不代表允许远程查看画面。控制者必须发起会话，电视端必须明确批准；批准后才请求 MediaProjection 授权。会话结束立即停止采集。

MediaProjection、前台服务和输入控制受 Android 版本、系统权限及厂商实现限制，必须逐机验证，不承诺静默授权或绕过 DRM。
