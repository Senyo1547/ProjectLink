ProjectLink 1.0  |  Windows 10 / 11 x64  |  快速上手

角色
Host 放在项目所有者的电脑，Dev 放在使用 Codex 的电脑。双方各解压自己的 ZIP 到普通本地目录，双击唯一的 EXE。无需安装 OpenSSH、创建 Windows 账户或交换密码。程序未签名，附源码。请先核对来源和 SHA256，不要关闭系统安全防护。

先试跑
1. 两台机器各自启动后输入 T 回车。本机自检会用临时文件测试路径、硬链接和真实 SSH 回环。通过后重新运行，直接回车开始。
2. 双方各自登录 Tailscale。未安装时可按提示调用 winget，安装可能要求管理员确认。安装后请重启程序。若系统没有 winget，请从 https://tailscale.com/download/windows 安装。程序检测默认安装路径。
3. Host 在 https://login.tailscale.com/admin/machines 选择自己的电脑 → Share → 私聊发邀请。Dev 使用自己的 Tailscale 账号接受。只需 Host 共享，Dev 不用共享自己的设备。已在同一网络且互通则跳过。
4. 注意 Tailscale 的共享是设备级。若机器还有文件共享、远程桌面或 SSH 等服务，先在网络访问策略中限定受邀用户只能连接该主机 TCP 42327，核对没有其他更宽的允许规则。不会配置时先用隔离的测试电脑，勿把有私人服务的整机直接共享。规则示例见 https://tailscale.com/docs/features/sharing 。工具只在 Tailscale IPv4 上临时监听，无需路由器端口映射，不会更改系统防火墙。
5. 第一次先用包内 Demo 文件夹走完下列步骤。Windows 防火墙阻止时，核实程序路径和对方 Tailscale IP，按需只允许该来源到 Host 的 TCP 42327。不要关闭防火墙。两台电脑保持联网、不睡眠。

每次协作
① Dev 启动，回车，将自动复制的 PL1/... 配对码私聊给 Host。仅交换本次 IP 和临时公钥。两端都要核实联系人，不能接受陌生人替发的配对码。
② Host 启动，回车，选项目目录。核对文件清单后输入 YES。若有隐私内容，退出并制作去敏副本，不能按文件单独取消。下一步直接回车跳过容器测试。已共享设备时再回车，粘贴 Dev 码。将 Host 生成的 PL1/... 码发给 Dev。
③ Dev 粘贴 Host 码后自动接收，等待配对最长 15 分钟。双方都不要关窗口。程序自动打开 Work 文件夹。Dev 用自己电脑上的 Codex 打开其中 project 目录，参照旁边的 Codex.txt 发起任务。不要将账号或凭据发给对方。首次试跑可手工修改 demo.py 以验证通道。
④ 工作完成，Dev 在程序内输入 SEND，查看文件和改动清单，输入 YES 回传。Host 的新副本保存在 %USERPROFILE%\ProjectLink\Review-随机数\project，旁边 Changes.txt 标注新增、修改、删除。只比较传输清单，未传文件不纳入比较。原目录从未被远程改写。请手工审阅并合并到自己的工作分支，不要拿回传目录直接覆盖原项目。确认收到后关闭窗口，Host 记得撤销 Tailscale 共享。
⑤ 关闭窗口可以停止新传输。已开始的容器测试可能继续执行，必要时去 Docker Desktop 停止 plink- 开头的对应容器。已经传出的副本不会被远程删除。断线后可重新配对，将上次 Work 目录的改动合并到新副本。没有自动断点续传或定时交付。单次连接最长 12 小时，通宵结束前预留回传时间。

边界与数据
• SSH 使用双向公钥校验，只接受一个专用数据通道，拒绝交互式 Shell、命令、SFTP 和转发。没有远端按路径取文件的接口。先在 Host 本地扫描生成快照，确认后仅发送该快照。临时 SSH 私钥只在进程内存。软件不会代登录 Codex 或自动运行项目。
• 默认复制 UTF-8 常见源码和文本。包括 JSON、CSV、TSV、笔记本和输出内容，可能含隐私。跳过点开头文件/目录、常见凭据名、链接、硬链接、重解析点、部分依赖和构建目录、二进制等。未解析 .gitignore，过滤并非保密审查。每文件最多 3 MiB，共 32 MiB、4000 个，最长相对路径 220 字节。请在选定前停止其他程序修改文件，避免云盘、映射盘和联接路径。不要选择桌面或整个文档目录。
• 只与可信联系人使用。项目内的 AGENTS.md、脚本及测试结果均可能包含不可信指令。Dev 应在单独工作目录审阅，保留 Codex 的沙盒及审批，不开放本地其他目录。双方确认可将相关内容用于模型分析后再启动 Codex。两端保留副本，按约定自行清理。
• 不能直接访问原 Windows 的 Conda、CUDA、GUI 或私人环境。必须依赖原环境时，由 Host 审阅回传代码后自行合并执行，将去敏日志交给 Dev。

可选 Python 测试
仅适合已装 Docker Desktop（默认路径、Linux 容器）的 Host。使用可信、无 VOLUME、含 python 和 pytest 及项目依赖的本机镜像。Demo 的测试镜像可在包所在目录运行 docker build -t pl-demo -f Demo.Dockerfile . ，此构建需要联网。请勿用真实项目目录做示例构建上下文。
Host 输入镜像名 pl-demo 后确认。Dev 也输入 YES 开启监视。让 Codex 每次在项目根创建空文件 PROJECTLINK-TEST，等待该文件消失并出现新 PROJECTLINK-RESULT.txt。再次测试前先移除上次结果。每次自动发送当时筛选后的全量副本，勿加入私人内容。测试期间 Dev 不要按回车，结束后回车退出监视再输入 SEND。
Host 在临时容器中执行 python -m pytest -q -p no:cacheprovider，无宿主机目录挂载，禁外网，非 root，文件系统只读，/tmp 可写，1 CPU、1 GiB 内存、每次约 130 秒、64 KB 日志、最多 20 次。容器降低风险，不能保证隔离恶意代码。不要对不可信项目启用。没有适配 GPU、外部数据库、宿主机解释器或通用命令。

测试范围
已在 Linux 验证共享逻辑、双向 SSH 回环、错误密钥、Shell 拒绝、文件回传及容器内使用的 Python 测试脚本。已交叉编译 Windows x64，未在真实 Windows、跨设备 Tailscale 或 Docker Desktop 上实测。详见源码包。
