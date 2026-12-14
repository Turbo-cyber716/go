# Android TV 客户端

## 当前版本能力

当前 Android TV 客户端已提供：
- 输入服务端地址与首次注册引导令牌。
- 生成并持久化设备 UUID。
- 调用 `POST /api/v1/tv/register` 注册设备。
- 使用 AndroidX Security Crypto 加密保存设备 token。
- 调用 `POST /api/v1/tv/pairing-code` 生成 6 位、5 分钟配对码。
- 使用设备 token 建立 WebSocket 连接并接收遥控消息。
- 收到消息后记录日志并回传 ACK。\n- 用户手动启用 Android AccessibilityService 后，可执行系统级“返回”和“主页”操作；其他按键明确回报不支持。

“返回”和“主页”在用户开启辅助功能权限后会调用 Android AccessibilityService 的系统操作接口；未开启权限或不支持的命令会返回 `unsupported_or_permission_disabled`。方向键和音量键目前仍未实现系统级注入，不能把当前版本当作完整遥控器使用。

## 首次注册

1. 服务端管理员在部署环境中设置高强度随机值 `DEVICE_BOOTSTRAP_TOKEN`。
2. 在 Android TV 上打开应用，填写 HTTPS 服务端地址、设备名称和该临时令牌。
3. 点击“注册设备”。注册成功后，设备 token 会使用 Android Keystore 支持的加密存储保存。
4. 点击“生成 6 位配对码”，在网页端登录账号并输入配对码完成绑定。
5. 在电视系统设置中按需开启应用的“遥控辅助权限”（Accessibility），该权限仅用于执行返回和主页操作。\n6. 点击“连接服务端”，设备建立 WSS/WS 连接。

首次注册引导令牌只用于本地开发/受控部署，不应硬编码进 APK，也不应提交到 Git。生产版本应进一步替换为短时一次性设备认领流程，并为引导令牌增加轮换和速率限制。

## 网络要求

- 生产环境必须使用 HTTPS/WSS。
- 服务端域名需要能被电视访问。
- 设备端 WebSocket 当前在 Activity 生命周期内连接；应用退出或 Activity 销毁后会断开。前台服务、断线自动重连和开机启动仍待实现。
- Android 设备可能限制后台网络与省电策略，需要逐品牌验证。

## 遥控执行限制

Android 普通应用不能无授权地向其他应用注入任意系统按键。不同厂商对 AccessibilityService、系统签名权限、设备管理权限的开放程度不同。当前客户端只做指令接收与确认，不会伪造执行成功。下一阶段需要通过用户明确开启的辅助功能服务实现可行的无障碍操作，并将不支持的命令如实标记为不支持；无法获得系统权限的设备可能只能支持有限操作。

屏幕共享必须由电视端用户主动发起并授予 MediaProjection 权限。应用不能静默录屏，也不会绕过 DRM 内容保护。
