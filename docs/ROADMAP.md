# 开发路线图

## Phase 1：工程基础
- [x] 仓库初始化
- [x] Go HTTP 服务、健康检查和设备 WebSocket 入口
- [x] MySQL 初始表结构
- [x] Nuxt 4 Web 页面骨架
- [x] Kotlin Android TV APK 工程骨架
- [ ] 本地环境联调与自动化测试
- [x] GitHub Actions Go/Nuxt 持续集成工作流（首次运行待结果）

## Phase 2：身份与设备
- [x] 邮箱注册与登录 API（bcrypt 密码哈希）
- [x] HMAC-SHA256 Bearer Token 与当前用户接口
- [x] Nuxt 注册/登录页面与登录状态恢复
- [x] 设备配对码、设备凭证数据库结构
- [ ] 令牌刷新与主动注销
- [x] 电视注册、独立设备凭证签发
- [x] 电视端一次性配对码（5 分钟有效）
- [x] 网页绑定与多设备列表 API
- [x] 设备独立凭证验证和 WebSocket 在线状态
- [ ] 电视端配对界面、首次绑定确认和凭证安全存储
- [ ] 设备凭证吊销、解绑与重连策略

## Phase 3：远程控制
- 电视端能力探测
- 方向键、确认、返回、主页、音量和静音
- 控制会话申请、电视端批准与结束
- 操作审计

## Phase 4：实时画面
- MediaProjection 用户授权
- WebRTC P2P 与 STUN 连通性验证
- 直连失败后评估 TURN

## Phase 5：加固与发布
- 安全审计、速率限制与告警
- 多电视型号兼容测试
- 部署与备份文档
