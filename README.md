# ProjectLink

Windows 10 / 11 x64 双端协作工具。项目所有者先核对清单，再通过 Tailscale 和受限 SSH 发送项目副本。开发者使用自己的编辑器或 Codex 修改副本，回传后由项目所有者审阅并合并。无需交换账号凭据。

## 下载与使用

从 [v1.0.0 发布页](https://github.com/Senyo1547/ProjectLink/releases/tag/v1.0.0) 下载对应的 ZIP，解压后运行其中的 EXE。首次启动输入 `T` 做本机自检。建议先用 [Demo](Demo) 试跑。

| 角色 | 下载包 | 操作 |
| --- | --- | --- |
| 项目所有者 | ProjectLink-Host.zip | 选择项目、核对文件清单、批准配对，审阅返回的副本 |
| 开发者 | ProjectLink-Dev.zip | 发送配对码、接收并编辑项目，输入 `SEND` 回传 |

双方分别登录 Tailscale。设备共享可能开放其他服务，请将受邀用户的访问范围限定到共享端 TCP 42327，结束后撤销共享。完整操作见 [中文指南](README.txt)。

## 使用限制

- 仅复制选定目录中的受支持文本。单个文件上限 3 MiB，总量 32 MiB，最多 4000 个文件。请人工检查敏感数据，过滤器不读取 .gitignore。
- 不开放远程终端，不覆盖原项目。已传出的副本会保留在接收端。
- 可选的 Python 测试需要共享端具备 Docker Desktop 和可信的 Linux 测试镜像。无法直接调用宿主机的 Conda、GPU 或桌面软件。
- Windows 程序未签名。已在 Linux 验证 SSH 回环与文件边界，尚未完成两台 Windows 设备及 Docker Desktop 联调。

## 开发

[构建与测试](build.txt) · [测试记录](testlog) · [第三方许可](LICENSES.txt)
