# Android TV 客户端

## 当前版本能力

当前 Android TV 客户端已提供：
- 输入服务端地址与管理员签发的一次性设备注册码。
- 生成并持久化设备 UUID。
- 调用 `POST /api/v1/tv/register` 注册设备。
- 使用 AndroidX Security Crypto 加密保存设备 token。
- 调用 `POST /api/v1/tv/pairing-code` 生成 6 位、5 分钟配对码。
- 使用设备 token 建立 WebSocket 连接并接收遥控消息。
- 收到消息后记录日志并回传 ACK。
- 用户手动启用 Android AccessibilityService 后，可执行系统级“返回”和“主页”操作。
- 通过 Android AudioManager 执行媒体音量加、减和静音操作。
- WebSocket 断线后指数退避自动重连（仅限前台 Activity 生命周期）。

“返回”和“主页”在用户开启辅助功能权限后会调用 Android AccessibilityService 的系统操作接口；未开启权限或不支持的命令会返回 `unsupported_or_permission_disabled`。方向键目前仍不支持通用系统级注入，不能把当前版本当作完整方向键遥控器使用。音量操作使用媒体音量流，不保证所有电视厂商均映射到电视主音量。

## 首次注册

1. 管理员通过 `POST /api/v1/admin/device-enrollment-codes` 创建一次性注册码（30 分钟有效、只能使用一次）。
2. 在 Android TV 上打开应用，填写 HTTPS 服务端地址、设备名称和该注册码。
3. 点击“注册设备”。注册成功后，设备 token 会使用 Android Keystore 支持的加密存储保存。
4. 点击“生成 6 位配对码”，在网页端登录账号并输入配对码完成绑定。
5. 在电视系统设置中按需开启应用的“遥控辅助权限”（Accessibility），该权限仅用于执行返回和主页操作。
6. 点击“连接服务端”，设备建立 WSS/WS 连接。

管理员 API 使用独立的 `ADMIN_API_KEY`（至少 32 字符）。电视注册时通过 `X-Device-Enrollment-Code` 请求头提交注册码；服务端仅保存注册码 SHA-256 摘要，成功注册后在同一数据库事务中消费注册码。注册码不得写入 APK 或提交到 Git。

## 网络要求

- 生产环境必须使用 HTTPS/WSS。
- 服务端域名需要能被电视访问。
- 设备端 WebSocket 在用户主动点击连接后运行于 Activity 生命周期内，网络断开会自动重连；应用退出或 Activity 销毁后会断开。前台服务和开机启动仍待实现。
- Android 设备可能限制后台网络与省电策略，需要逐品牌验证。

## 遥控执行限制

Android 普通应用不能无授权地向其他应用注入任意系统按键。不同厂商对 AccessibilityService、系统签名权限、设备管理权限的开放程度不同。当前客户端仅在用户明确开启辅助功能后执行返回和主页；音量通过 AudioManager 调整媒体音量；方向键尚未实现，无法获得系统权限的设备可能只能支持有限操作。

屏幕共享必须由电视端用户主动发起并授予 MediaProjection 权限。应用不能静默录屏，也不会绕过 DRM 内容保护。


## WebSocket 自动重连

用户在电视端点击“连接服务端”后，应用会在当前前台页面生命周期内维持 WebSocket 连接。连接异常关闭或网络中断时，客户端使用指数退避自动重连，等待时间从 2 秒逐步增加，最长 60 秒；连接成功后重置退避计数。用户退出应用或 Activity 销毁时会取消重连并关闭连接。

当前实现仍属于前台 Activity 生命周期连接，不是开机自启或后台常驻服务。电视端长期无人操作、系统回收进程或设备重启后，需要重新打开应用并启动连接；后续版本再评估由用户明确启用的前台服务方案，并遵守 Android 后台执行限制。


## 遥控指令能力

电视端在辅助功能服务启用后可执行系统返回、主页，以及通过 `AudioManager` 调整媒体音量（加、减、静音）。方向键目前仍返回不支持状态；Android 普通第三方应用没有通用的系统级 D-Pad 按键注入权限，需按厂商接口或系统签名权限另行适配。


## 设备解绑与凭证撤销

网页端解除绑定后，服务端删除当前账号的设备关联。如果设备没有其他账号绑定，服务端会撤销该设备全部有效凭证、将设备标记为 disabled，并关闭现有 WebSocket。电视端下次连接时必须重新通过一次性注册码注册。


## 远程控制授权会话

网页发起控制请求后，电视端会显示明确的允许/拒绝对话框。只有用户选择允许，服务端才将会话置为 active。所有遥控命令都要求当前用户与设备存在 active 会话。用户结束会话、电视断线、授权请求超过 2 分钟未响应或单次控制超过 30 分钟时，会话失效；断线重连后必须重新授权。


## 屏幕共享与 WebRTC 实时画面

电视端在存在 active 控制会话时，用户可以手动点击“开始屏幕共享（需电视系统授权）”。应用随后调用 Android 系统 MediaProjection 授权界面；只有用户在系统界面确认后，才启动声明了 `mediaProjection` 类型的前台服务。服务使用 WebRTC `ScreenCapturerAndroid` 捕获画面、创建视频轨道，并等待网页端发起 offer。网页端点击“连接电视画面”后创建接收视频的 RTCPeerConnection，双方通过已鉴权的设备 WebSocket 和会话信令 API 交换 SDP/ICE。当前配置 STUN 直连。

- “停止屏幕共享”会停止服务并释放 ScreenCapturerAndroid、PeerConnection、VideoTrack、VideoSource、SurfaceTextureHelper 和 EGL 资源。
- 服务端发送 `session.ended` 或电视端 Activity 销毁时，客户端会停止屏幕采集。
- 系统拒绝授权、控制会话变化或服务启动失败时，不会继续采集。
- Android 14+ 的 MediaProjection 前台服务权限已在 Manifest 中声明。
- 网页端已加入实时画面区域和接收视频轨道逻辑；Android 已加入 offer/answer、ICE candidate 和视频轨道发送实现。**GitHub Actions 编译成功不等于真实电视端到端验证成功**，目前没有实机结果。
- DRM 保护内容可能无法采集；应用不绕过系统授权或 DRM。

当前尚未配置 TURN；在运营商 NAT、企业防火墙或 UDP 受限网络中，STUN 直连可能失败。真实电视的系统授权弹窗、通知显示、不同分辨率、编码性能、网络穿透及 DRM 行为仍需设备验证。
