# Windows 模拟电视

该程序用于没有实体电视时验证设备注册后的 WebSocket、控制授权和遥控命令回执。它不会模拟 Android 系统权限、真实按键输入或屏幕采集。

## 前置条件

- Go 1.23+
- Go 服务与 MySQL 已启动
- 已执行数据库迁移
- 已注册一台电视并取得设备独立 token
- 电视已在网页账号下完成配对

## 运行

在仓库根目录执行：

```powershell
cd server
go run ./cmd/tv-simulator -url ws://127.0.0.1:8080/api/v1/ws -token "<DEVICE_TOKEN>" -name "Windows 模拟电视" -auto-approve-sessions
```

`-auto-approve-sessions` 仅供模拟器测试，收到控制会话请求时自动返回批准。真实 Android TV 不会自动批准，必须由电视用户在电视屏幕上确认。

运行后打开网页设备列表，应看到设备变为在线。网页发起控制请求后，模拟器会批准会话；网页随后可以发送遥控指令，模拟器在终端记录指令并返回 `simulated` ACK。按 Ctrl+C 结束程序，设备变为离线，控制会话自动结束。

## 端到端冒烟测试

仓库根目录另开 PowerShell 窗口：

```powershell
.\scripts\test-control-session.ps1 -ApiBase http://localhost:8080
```

脚本会提示登录、选择设备，等待批准，发送一次 `enter` 命令并结束会话。命令返回 `simulated` 只代表模拟器收到了消息，不代表真实电视执行。

## 当前边界

- 已验证的自动化构建不等于真实电视兼容性验证。
- 模拟器不模拟 AccessibilityService、MediaProjection、遥控器按键映射或 DRM。
- 当前 Android TV 真正可执行的操作仍受系统辅助功能与厂商限制。
- 屏幕采集和 WebRTC 视频传输尚未实现。
- 生产环境必须使用 HTTPS/WSS；不要把设备 token 或管理员密钥提交到 Git。
