# Windows 模拟电视

此程序用于没有实体电视时验证设备 WebSocket 的连接生命周期。它不会模拟 Android 系统权限、遥控输入或屏幕采集。

## 前置条件

- Go 1.23+
- 已启动 Go 服务和 MySQL
- 已完成数据库迁移
- 已通过开发注册接口取得设备独立 token

## 运行

在仓库根目录执行：

```powershell
cd server
go run ./cmd/tv-simulator -url ws://127.0.0.1:8080/api/v1/ws -token "<DEVICE_TOKEN>" -name "Windows 模拟电视"
```

运行后打开网页设备列表，应看到设备变为在线。按 Ctrl+C 结束程序，设备应变为离线。

## 当前边界

服务端当前 WebSocket 已实现设备凭证校验、在线/离线状态和服务端 Ping/Pong 心跳。模拟器额外发送的 JSON 心跳目前只用于日志/协议预留，服务端尚未实现遥控命令下发。因此本工具当前验证的是连接与在线状态，不代表完整遥控链路已经打通。

不要把开发引导令牌写入模拟器命令行、脚本或提交到 Git；只传入设备独立 token。生产环境必须使用 WSS。
