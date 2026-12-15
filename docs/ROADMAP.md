# 开发路线图

## Phase 1：工程基础
- [x] Go HTTP 服务、健康检查和设备 WebSocket
- [x] MySQL 初始表结构与迁移
- [x] Nuxt 4 Web 页面和 Android TV APK 工程
- [x] Go、Nuxt、Android CI 构建
- [x] Windows WebSocket 命令行模拟电视
- [x] 浏览器虚拟电视：一次性 WebSocket 凭证、手动授权与屏幕共享
- [x] 控制会话专属短时 TURN 凭证，Android TV 与浏览器按需获取 ICE 配置
- [x] WebRTC 连接路径识别：区分 P2P 直连与 TURN 中继
- [x] 浏览器 ICE 失败后自动尝试一次重新协商
- [x] Windows PowerShell 虚拟设备自动注册与配对码生成
- [x] Chromium 浏览器 WebRTC Loopback 自动化测试（合成视频轨道、SDP/ICE 协商、接收轨道、连接释放）
- [ ] 浏览器虚拟电视与网页控制端连接真实 Go/MySQL 服务的端到端自动化测试

## Phase 2：身份与设备
- [x] 邮箱注册/登录、bcrypt 密码哈希、JWT
- [x] 管理员签发 30 分钟一次性电视注册码
- [x] 电视独立凭证签发与加密存储
- [x] 电视端 6 位配对码（5 分钟有效）
- [x] 网页绑定、多设备列表
- [x] 解除绑定、最后一个账号解绑时吊销设备凭证
- [x] 断线自动重连与连接关闭信号
- [ ] 设备首次绑定确认、令牌轮换和速率限制

## Phase 3：远程控制
- [x] 设备 WebSocket 双向命令与 ACK
- [x] 网页请求控制会话
- [x] 电视端明确批准/拒绝控制请求
- [x] 用户主动结束会话
- [x] 电视断线/重连时结束旧会话
- [x] 2 分钟授权请求超时、单次会话最长 30 分钟
- [x] 服务端强制要求当前用户拥有 active 会话才接受遥控命令
- [x] Windows 模拟器可选择自动批准并回执模拟命令
- [x] Windows PowerShell 端到端冒烟测试脚本
- [ ] 方向键和确认键在不同 Android TV 厂商上的真实执行
- [ ] 操作审计、并发会话和账号角色细化

## Phase 4：实时画面
- [x] Android MediaProjection 系统授权（电视端显式系统确认）
- [x] 前台服务与屏幕采集生命周期（通知指示、停止与资源释放）
- [x] 屏幕帧编码与 WebRTC 视频轨道传输实现
- [ ] 真实电视画面、编码性能与网络穿透验证
- [x] WebRTC 信令 API 基础（会话鉴权、消息持久化与设备转发）
- [x] Android/浏览器 RTCPeerConnection、SDP/ICE 协商与 STUN 信令实现
- [ ] 真实设备 STUN/P2P 连通性验证
- [x] 接入可选 coturn TURN REST 临时凭证与双端 ICE 配置
- [ ] 真实网络下验证 P2P 失败后的 TURN relay 回退
- [ ] DRM 黑屏和不同电视型号兼容性验证

## Phase 5：发布与运维
- [x] Go 同进程托管 Nuxt 静态构建
- [x] Dockerfile 与 Docker Compose 最小部署定义
- [ ] 目标 VPS 首次部署验证
- [ ] 一键部署、数据库备份与恢复
- [ ] HTTPS/WSS、密钥轮换、速率限制和安全审计
- [ ] 多型号真实电视测试与 APK 正式签名
