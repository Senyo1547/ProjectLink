# ProjectLink 2.1.1

两台 Windows 电脑之间的临时项目协作。项目所有者选择文件，开发者拿到独立副本，修改后回传到新文件夹。双方使用自己的工具和账号，ProjectLink 不要求任何 ChatGPT 凭据。

| 使用者 | Windows 10 / 11 x64 下载 |
| --- | --- |
| 共享端 · 持有原项目 | [ProjectLink-Host.zip](https://github.com/Senyo1547/ProjectLink/releases/download/v2.1.1/ProjectLink-Host.zip) |
| 开发端 · 编辑项目 | [ProjectLink-Dev.zip](https://github.com/Senyo1547/ProjectLink/releases/download/v2.1.1/ProjectLink-Dev.zip) |

建议两端都更新到 v2.1.1。请先核对 [SHA-256](SHA256.txt)。完整解压，双击对应 EXE。需要 WebView2 Runtime。首次建议先做本机演练。

**旧版回传提示“无效操作”时**，请先保留开发端的工作副本。更新开发端后重新配对，把改动合并到新工作副本，再预览回传。只更新共享端无法修复旧开发端的按钮。

## 第一次试用

1. 同一台电脑上打开两个程序，都选 **本机演练**。此模式仅监听 127.0.0.1，无需 Tailscale。
2. Host 点击 **选择项目 → 用示例项目试试**，检查文件，点 **生成邀请**。邀请码会自动复制。
3. Dev 点击 **输入邀请码 → 从剪贴板粘贴 → 开始连接**。由开发者报出短码，Host 核对一致后点 **一致，发送所选文件**。
4. Dev 点 **打开目录**，在里面的 project 下修改 demo.py。也可以用 **复制路径** 和 **复制 Codex 提示词**，在自己的 Codex 中工作。
5. Dev 点击 **预览与回传**。首次预览默认全选，按需取消勾选。刷新或返回后重新预览会保留仍存在的已选路径，新增文件需手动勾选。核对数量后点 **回传副本 → 确认**。
6. Host 保存到新目录并回复成功后，Dev 显示 **回传已完成**。Host 查看 Changes.txt 和修改后的 project，审阅后再合并。未回传的文件可能显示为缺失，请保留原件。再次协作需生成新邀请。

## 两台电脑 · WireGuard

1. Dev 打开 **WireGuard → 复制部署给 Codex**。把复制内容私发给 Host，由她粘贴到自己的 Codex。可先查看 [部署模板](Host-Setup.txt)。软件只复制说明，不会自行安装 VPN、启用隧道或放行端口。
2. 仅在 Dev 点击复制、使用默认隧道名时，程序尝试从 `%LOCALAPPDATA%\ProjectLink\ProjectLinkWG-public.txt` 读取单独保存的公钥。若未附带，请单独核对公钥。不要在此文件保存私钥。双方保留各自私钥，使用可信渠道核对公钥和公网入口。
3. 选择不与双方路由冲突的专用 IPv4 地址。两端只配置各自的 `Address = 本机地址/32`，Peer 只允许对端 `/32`。Dev 的 Endpoint 填 Host 公网地址和 UDP 端口。不要写默认路由、DNS、转发或脚本。若有 NAT，Host 仅映射选定的 UDP 端口。
4. **激活前确认防火墙隔离。** 仅放行 Dev 经指定接口访问 Host 隧道地址的 TCP 42327，Dev 拒绝隧道发起的新入站连接。检查其他放行规则，尤其 SMB、RDP 和 SSH。AllowedIPs 不限制端口。不可将 TCP 42327 映射到公网。
5. 激活后双方选 WireGuard，填写相同的 Host 和 Dev 地址（界面中不带 /32），隧道名填各自本机名称。点击重新检测。检测会检查活动网卡和路由，不能证明已握手或防火墙已隔离。用 Demo 完成首次配对、回传后才选择真实项目。结束后停用专用隧道并按需撤销规则。

## 两台电脑 · Tailscale

双方选 **Tailscale**。首次由程序检查并引导安装 Tailscale，各自登录。共享端通过 [设备管理](https://login.tailscale.com/admin/machines) 把设备共享给开发者，开发者接受。网络互通后重复上面的邀请流程。只用可信私聊交换邀请，双方确认短码前不发送项目内容。

**设备级共享可能暴露其他服务。** 请依照 [Tailscale 共享文档](https://tailscale.com/docs/features/sharing) 限制受邀用户只访问 Host 的 TCP 42327，核对没有更宽的允许规则。工具不会自动更改网络策略、防火墙、Windows 账户或 OpenSSH 配置。完成后撤销设备共享。

## 范围和限制

- 通过受限 SSH 通道传送确认后的文件快照。没有远程终端、SFTP、按路径任意读取或覆盖原项目的接口。配对有效 15 分钟，核对限时 3 分钟，协作最长 12 小时。断线需重连。
- 默认仅传输支持的 UTF-8 文本。单个文件上限 3 MiB，共 32 MiB、4000 个文件。文件过滤不解析 .gitignore，配置、表格、笔记本和源代码仍可能携带敏感数据。先检查再勾选。
- 可选 Docker 测试会执行收到的代码，默认关闭。不会直接调用对方已有的 Windows、Conda、CUDA 或图形软件。详见 [完整说明](README.txt)。
- 已通过 Windows x64 本机 Demo 收发、授权拒绝、文件边界、地址策略和模拟路由表测试。Windows 程序未签名。真实双机 WireGuard、Tailscale、Docker Desktop 仍需在双方环境验证。

## 开发

Go + Wails v2 + React，前端资源嵌入可执行文件。见 [构建步骤](build.txt)、[测试记录](testlog)、[第三方许可](LICENSES.txt)。
