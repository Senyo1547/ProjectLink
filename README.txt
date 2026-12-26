ProjectLink 2.1.1  |  Windows 10 / 11 x64
共享端 Host 选项目，开发端 Dev 接收副本。建议两端都更新到 2.1.1，无法连接 1.x。
旧开发端回传提示「无效操作」时，先保留工作副本。更新开发端后重新配对，把改动合并到新副本，再预览回传。只更新共享端无法修复旧开发端的按钮。

准备
完整解压，双击 ProjectLink-Host.exe 或 ProjectLink-Dev.exe。只需自己的 Windows 普通账户，不用登录别人的 ChatGPT。程序未签名，请核对来源，勿关闭系统安全保护。若缺少 Microsoft Edge WebView2 Runtime，请通过 https://developer.microsoft.com/microsoft-edge/webview2/ 安装 Evergreen Runtime。
程序启动时自动检查本地硬链接、中文路径、目录边界和 SSH 回环。检测失败时请查看提示，确保 Windows 临时目录位于支持硬链接的本地磁盘，点击重新检测。

本机演练
同一台电脑运行两个不同的 EXE，双方均选择「本机演练」。共享端点「选择项目 → 用示例项目试试」，默认不开启 Docker。按下方步骤配对。示例 demo.py 中加法故意写成了减法，可用它练习修改与回传。

WireGuard
1. Dev 选 WireGuard，点「复制部署给 Codex」，私发给 Host 在本机 Codex 粘贴。若未附带 Dev 公钥，请另行交换公钥。默认隧道名下 Dev 仅在复制时尝试读取 %LOCALAPPDATA%\ProjectLink\ProjectLinkWG-public.txt。这里仅存放单独的公钥，绝不能写私钥。Host 也可以从本机复制通用部署步骤。
2. 双方在官方 WireGuard 内配置专用隧道。本机 Address 和对端 AllowedIPs 各为单个 /32。仅 Dev 设置 Host 公网 UDP Endpoint。公网禁止映射 TCP 42327，不设置 DNS、默认路由或转发。
3. 激活前限制 Host 防火墙只允许 Dev 经专用隧道访问 Host 隧道 IP 的 TCP 42327，Dev 禁止对端新建入站连接。检查已有宽泛规则。WireGuard 地址限制不能替代防火墙。
4. 启用后在程序中填本机隧道名称和双方隧道 IP（不含 /32），重新检测。成功仅表示本机接口与路由符合要求。先使用示例项目核对短码和回传。协作后请停用专用隧道，按需撤销规则。

Tailscale
1. 两端选择 Tailscale。程序检测 Tailscale，缺失时可点「一键安装」调用 winget。Windows 可能要求管理员批准。请各自登录。若安装或登录未完成，用官方下载页 https://tailscale.com/download/windows 安装至默认目录，从系统托盘登录 Tailscale，点重新检测。
2. 网络已互通可跳过本步。否则 Host 在 https://login.tailscale.com/admin/machines 找到本机，点 Share，发私人邀请给 Dev 并由对方接受。请勿公开分享。Tailscale 设备共享可能开放其他服务，先依照 https://tailscale.com/docs/features/sharing 限制受邀用户只访问本机 TCP 42327，确认没有更宽的允许规则。程序不会替你修改防火墙或 Tailscale 权限。
3. 连接失败时确认双方选择相同模式，Tailscale 在线，Host 未关闭，防火墙允许来自 Dev 指定 Tailscale 地址、目标为 Host Tailscale 地址的 TCP 42327。不要配置公网映射或关闭防火墙。

配对和回传
1. Host 选择项目文件夹并检查清单。按需取消勾选，生成邀请。邀请仅有效 15 分钟，内含地址、临时公钥和随机连接凭证，只能私发给可信开发者。请不要分享截图或上传到公开仓库。
2. Dev 粘贴完整 PL2 邀请码，点开始连接。两端将显示 8 位核对码。Dev 通过双方可信的聊天渠道先报出短码。Host 必须核对一致才能点发送。不一致就取消。3 分钟内未确认，连接会失效。
3. Dev 在 %USERPROFILE%\ProjectLink\Work-随机数\project 下工作。可复制路径和 Codex 提示词。先审阅项目指令、脚本和依赖，保留本机沙盒和执行审批。不要把个人文件放入副本。模型可能处理提交给它的代码或日志，请确保对方知情同意。
4. 改完后 Dev 点「预览与回传」，检查差异和文件清单。首次预览默认全选，按需取消勾选。文件内容以预览时为准，有新修改请先刷新。刷新或重新预览会保留仍存在的已选路径，新增文件需手动勾选。核对数量后点「回传副本」并确认。共享端保存并回复成功后，开发端显示「回传已完成」。未勾选的文件可能显示为缺失，请保留原件。
5. Host 收到的新副本位于 %USERPROFILE%\ProjectLink\Review-随机数\project。上一级的 Changes.txt 列出新增、修改和缺失。审阅后手动合并，不要用副本覆盖原项目。连接最长 12 小时，保持在线不休眠。断线后重新配对，手动将已有改动合并到新工作副本。
6. 关闭窗口可停止传输。传出副本无法远程收回，双方应按约定清理。使用 Tailscale 时记得撤销设备共享。

文件范围
本工具只支持常见源码和文本快照。每文件不超过 3 MiB，合计不超过 32 MiB、4000 个文件，相对路径至多 220 字节。自动跳过点开头的文件及文件夹、常见凭据名称、虚拟环境、链接、硬链接、重解析点及二进制等。不会读取 .gitignore。请手动检查 CSV、笔记本、配置和代码里的敏感内容。避免云盘、网络盘和扫描期间的并发修改。

可选 Docker 测试
仅用于可信项目。共享端需要在默认路径安装 Docker Desktop，使用本地 Linux 容器和可信、不声明 VOLUME、内含 python 和 pytest 以及依赖的镜像。演练可在包的解压目录用 docker build -t pl-demo -f Demo.Dockerfile . 构建。需联网，请勿用私人项目目录做构建上下文。共享端选择项目后勾选测试并输入镜像名。
开发端可在「预览与回传」里选中并发送文件运行一次测试，或单独开启自动测试，再复制带测试说明的提示词。自动模式一旦在工作目录根发现 PROJECTLINK-TEST，就会发送当前全部符合条件的文件，包括新增文件。请在每次触发前移除旧 PROJECTLINK-RESULT.txt，等待新结果生成。该文件名为测试保留，可能被覆盖。回传前先关闭自动测试。
容器运行 python -m pytest -q -p no:cacheprovider，不挂载宿主目录，禁外网，非 root，只读文件系统和临时可写 /tmp。1 CPU、1 GiB 内存，最多 20 次，每次约 130 秒、64 KB 日志。容器不能保证隔离恶意代码。连接中止时请在 Docker Desktop 检查并按需停止残留的 plink- 容器。此功能不使用宿主机的 Conda、GPU 或桌面软件。
