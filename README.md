# Xiaomi HyperOS USB-C Headset Key Fix

我制作这个模块来修复 Xiaomi HyperOS 把 USB-C 耳机的下一曲和上一曲按键识别成音量键的问题。模块按 USB 音频接口和线控的按键事件识别耳机，支持提供 `KEY_NEXTSONG`（163）和 `KEY_PREVIOUSSONG`（165）的 USB-C 耳机线控。

I built this module to restore next and previous track controls for USB-C headsets on Xiaomi HyperOS. It detects USB audio devices whose inline controls provide `KEY_NEXTSONG` (163) and `KEY_PREVIOUSSONG` (165).

## 安装

1. 从 [Releases](https://github.com/DuhMatt/xiaomi-hyperos-usb-c-headset-key-fix/releases/latest) 下载 `Xiaomi-HyperOS-USB-C-Headset-Key-Fix-v*.zip`。
2. 在 Magisk 或 KernelSU 管理器中选择本地 ZIP 安装，然后重启。
3. 按耳机线控双击中键切换下一曲，三击中键切换上一曲。单击中键控制播放／暂停，线控音量键调节音量。

我在小米 17 Ultra（`25128PNA1C`）、HyperOS `OS4.0.9.0.XPACNXM`、Android 17 上用 KernelSU 刷入模块并重启，确认 Bose Noise Cancelling Wired Earbuds 的双击下一曲、三击上一曲、单击播放／暂停和音量键都能正常使用。

## 工作原理

模块查找同时满足这些条件的输入设备：来自 USB 总线、所属 USB 设备提供 USB Audio Class 接口、线控输入提供按键代码 163 和 165。模块接管该线控，把 163 和 165 分别发送为下一曲和上一曲，并把其余线控按键转发给系统。

## 从源码构建

需要 Go 和 PowerShell 7。发行版使用 Go 1.27.5 构建，无第三方 Go 依赖。

```powershell
pwsh -File ./build.ps1
```

构建脚本将 ARM64 程序和模块文件打包到 `dist/`，无需 Android SDK。

## 许可证

本项目采用 [GPL-3.0](LICENSE)。模块 ZIP 中的 `META-INF/com/google/android/update-binary` 来自 [topjohnwu/Magisk 的官方安装脚本](https://github.com/topjohnwu/Magisk/blob/cf47214ee4912ed1538fbea3d09ba9dd9b5746b0/scripts/module_installer.sh)。
