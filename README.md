# Bose Wired KeyFix

恢复 Bose Noise Cancelling Wired Earbuds（USB-C 直插）在小米 HyperOS 上的线控切歌功能。实测设备为小米 17 Ultra（`25128PNA1C`），HyperOS `OS4.0.9.0.XPACNXM`，Android 17。

Fixes next/previous track controls for Bose Noise Cancelling Wired Earbuds on Xiaomi HyperOS. The module requires root and supports ARM64 Android devices.

## 安装

1. 从 [Releases](https://github.com/DuhMatt/bose-wired-keyfix/releases/latest) 下载 `Bose-Wired-KeyFix-v*.zip`。
2. 在 Magisk 或 KernelSU 管理器中从本地安装 ZIP，然后重启。
3. 插上 Bose 耳机，确认中键单击播放／暂停、双击下一曲、三击上一曲，线控 `+`、`−` 调节音量。

上述五项操作均在小米 17 Ultra 上用 KernelSU root 权限临时运行模块程序时通过实测。Magisk 使用同一安装格式，Magisk 本机运行和安装后开机流程尚未实测。需要停用时，在管理器中禁用或卸载模块后重启。

## 工作原理

在实测机型上，Linux 输入设备能正确收到 `KEY_NEXTSONG`（163）和 `KEY_PREVIOUSSONG`（165），HyperOS 分发时把它们分别变成了音量减和音量加。实体音量键使用不同的扫描码 `114`、`115`。

模块仅匹配 USB VID:PID `05a7:4101` 且名称与该款 Bose 耳机一致的输入设备。服务通过 evdev 捕获该耳机的线控事件，用 Android 的 `cmd media_session dispatch` 发送切歌指令，并用 uinput 转发其余按键。此模块直接在后台运行，无需挂载系统文件。

## 从源码构建

需要 Go 和 PowerShell 7。发行版使用 Go 1.27.5 构建，无第三方 Go 依赖。

```powershell
pwsh -File ./build.ps1
```

构建脚本将 ARM64 程序和模块文件打包到 `dist/`，无需 Android SDK。

## 许可证

本项目采用 [GPL-3.0](LICENSE)。模块 ZIP 中的 `META-INF/com/google/android/update-binary` 来自 [topjohnwu/Magisk 的官方安装脚本](https://github.com/topjohnwu/Magisk/blob/cf47214ee4912ed1538fbea3d09ba9dd9b5746b0/scripts/module_installer.sh)。
