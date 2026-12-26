# ProjectLink 2

两台 Windows 电脑之间的临时项目协作。项目所有者选择文件，开发者拿到独立副本，修改后回传到新文件夹。双方使用自己的工具和账号，ProjectLink 不要求任何 ChatGPT 凭据。

| 使用者 | Windows 10 / 11 x64 下载 |
| --- | --- |
| 共享端 · 持有原项目 | [ProjectLink-Host.zip](https://github.com/Senyo1547/ProjectLink/releases/download/v2.0.0/ProjectLink-Host.zip) |
| 开发端 · 编辑项目 | [ProjectLink-Dev.zip](https://github.com/Senyo1547/ProjectLink/releases/download/v2.0.0/ProjectLink-Dev.zip) |

两个角色都需要 2.x。完整解压，双击对应 EXE。需要 WebView2 Runtime。首次建议先做本机演练。

![共享端环境检查界面（演示地址）](preview.png)

## 第一次试用

1. 同一台电脑上打开两个程序，都选 **本机演练**。此模式仅监听 127.0.0.1，无需 Tailscale。
2. Host 点击 **选择项目 → 用示例项目试试**，检查文件，点 **生成邀请**。邀请码会自动复制。
3. Dev 点击 **输入邀请码 → 从剪贴板粘贴 → 开始连接**。由开发者报出短码，Host 核对一致后点 **一致，发送所选文件**。
4. Dev 点 **打开目录**，在里面的 project 下修改 demo.py。也可以用 **复制路径** 和 **复制 Codex 提示词**，在自己的 Codex 中工作。
5. Dev 点击 **预览与回传 → 回传副本 → 确认**。Host 在新目录查看 Changes.txt 和修改后的 project，审阅后再合并。

## 两台电脑

双方选 **跨设备协作**。首次由程序检查并引导安装 Tailscale，各自登录。共享端通过 [设备管理](https://login.tailscale.com/admin/machines) 把设备共享给开发者，开发者接受。网络互通后重复上面的邀请流程。只用可信私聊交换邀请，双方确认短码前不发送项目内容。

**设备级共享可能暴露其他服务。** 请依照 [Tailscale 共享文档](https://tailscale.com/docs/features/sharing) 限制受邀用户只访问 Host 的 TCP 42327，核对没有更宽的允许规则。工具不会自动更改网络策略、防火墙、Windows 账户或 OpenSSH 配置。完成后撤销设备共享。

## 范围和限制

- 通过受限 SSH 通道传送确认后的文件快照。没有远程终端、SFTP、按路径任意读取或覆盖原项目的接口。配对有效 15 分钟，核对限时 3 分钟，协作最长 12 小时。断线需重连。
- 默认仅传输支持的 UTF-8 文本。单个文件上限 3 MiB，共 32 MiB、4000 个文件。文件过滤不解析 .gitignore，配置、表格、笔记本和源代码仍可能携带敏感数据。先检查再勾选。
- 可选 Docker 测试会执行收到的代码，默认关闭。不会直接调用对方已有的 Windows、Conda、CUDA 或图形软件。详见 [完整说明](README.txt)。
- 已在 Linux 验证 SSH 回环、拒绝授权、文件边界、回传和 Python 测试脚本。React 界面使用模拟桌面接口做交互测试。Windows 程序未签名，尚未在 Windows 双机或 Docker Desktop 实机联调。

## 开发

Go + Wails v2 + React，前端资源嵌入可执行文件。见 [构建步骤](build.txt)、[测试记录](testlog)、[第三方许可](LICENSES.txt)。
