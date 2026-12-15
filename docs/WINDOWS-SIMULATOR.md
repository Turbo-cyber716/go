# Windows 模拟电视

当前提供两种模拟方式：

1. **浏览器虚拟电视（推荐）**：在 Windows Chrome/Edge 中模拟电视端授权和屏幕共享，可与网页遥控端进行真实 WebRTC SDP/ICE 协商和视频传输测试，不需要实体电视。
2. **Go 命令行模拟器**：用于快速验证设备 WebSocket、控制授权和遥控命令回执；不提供视频画面。

## 浏览器虚拟电视（推荐）

### 前置条件

- Go 服务和 MySQL 已启动，并已执行全部数据库迁移。
- Windows 使用最新版 Chrome 或 Edge；屏幕共享需要安全上下文（HTTPS 或 localhost）。

### 无实体电视时创建虚拟设备

仓库提供 PowerShell 5.1 兼容脚本，可直接调用现有管理员注册码接口创建一台虚拟电视，无需 Android 设备：

```powershell
.\scripts\create-windows-virtual-tv.ps1 -ApiBase http://localhost:8080
```

脚本会安全提示输入 `ADMIN_API_KEY`，自动申请一次性注册码、注册 Windows 虚拟设备并生成 6 位配对码。随后：

1. 登录网页端，在设备管理页面输入脚本显示的 6 位配对码。
2. 打开网页端 `/simulator`，粘贴脚本显示的设备 Token。
3. 按下方步骤请求控制授权并开始屏幕共享。

设备 Token 只显示一次，不会写入文件或输出到脚本日志。请勿提交到 Git、截图公开或发送给他人。配对码 5 分钟有效；过期后可使用该虚拟设备的 Token 调用配对码接口重新生成。

### 操作步骤

1. 登录 TCL Remote Care，打开设备管理页面。
2. 在另一标签页打开 `/simulator`。
3. 粘贴测试电视的设备 Token，点击“连接模拟电视”。
4. 返回设备管理页，向该设备请求控制授权。
5. 在虚拟电视页明确点击“允许本次远程控制”。
6. 在虚拟电视页点击“开始共享 Windows 屏幕”，在浏览器系统弹窗中选择要共享的屏幕、窗口或标签页。
7. 返回设备管理页，点击“连接电视画面”。浏览器应在实时画面区域显示虚拟电视共享的内容。
8. 停止共享或结束会话，确认两端画面和连接均停止。

### 安全机制

浏览器不能像原生 Android App 一样为 WebSocket 设置 Authorization 请求头。因此虚拟电视先使用设备 Token 调用 `POST /api/v1/tv/simulator-ticket`，换取 60 秒有效、只能使用一次的短时凭证，再通过该凭证连接设备 WebSocket。服务端只保存凭证摘要，且凭证只允许用于一次 WebSocket 握手。原始设备 Token 不会放进 WebSocket URL，也不会写入浏览器本地存储。

虚拟电视的屏幕共享必须由 Windows 用户通过浏览器权限弹窗主动授权。它只是测试替身，不代表 Android MediaProjection 或电视厂商兼容性已经通过验证。

## Go 命令行模拟器

在仓库根目录执行：

```powershell
cd server
go run ./cmd/tv-simulator -url ws://127.0.0.1:8080/api/v1/ws -token "<DEVICE_TOKEN>" -name "Windows 模拟电视" -auto-approve-sessions
```

`-auto-approve-sessions` 仅供命令行模拟器测试。运行后网页设备列表应显示设备在线；网页发起控制请求后，模拟器会自动批准，并对遥控指令返回 `simulated`。该回执只代表模拟器收到消息，不代表真实电视执行。

## PowerShell 控制会话冒烟测试

仓库根目录另开一个 PowerShell 窗口：

```powershell
.\scripts\test-control-session.ps1 -ApiBase http://localhost:8080
```

脚本会提示登录并选择设备，等待模拟器批准会话，发送一次 `enter` 指令，然后结束会话。

## CI 浏览器 WebRTC 自动化测试

Web 前端 CI 使用 Playwright + Chromium 执行 `web/tests/webrtc-loopback.spec.ts`，以浏览器 Canvas 合成视频轨道建立两个本地 RTCPeerConnection，验证 Offer/Answer、ICE 收集、连接建立、远端视频轨道接收及停止后的资源释放。该测试不需要摄像头、实体电视或 coturn。

该测试属于浏览器 WebRTC 引擎冒烟测试，不会启动 Go/MySQL 服务，也不会覆盖网页登录、设备配对、电视授权和完整产品信令流程；这些仍列为下一阶段集成测试。

## 当前边界

- 自动化构建和浏览器虚拟电视测试不等于真实 Android TV 兼容性验证。
- 浏览器虚拟电视模拟的是 WebSocket、授权流程、WebRTC 信令和浏览器屏幕共享；不模拟 AccessibilityService、Android MediaProjection、电视遥控器按键映射或 DRM。
- 当前 Android TV 真正可执行的操作仍受系统辅助功能与厂商限制。
- TURN 凭证服务端和浏览器端已接入；实际 TURN relay 需要部署 coturn 并配置环境变量。Android TV 与浏览器端均会在活动控制会话内获取短时 TURN 凭证。
- 生产环境必须使用 HTTPS/WSS；不要把设备 Token 或管理员密钥提交到 Git。
