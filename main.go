package main

import (
	"bufio"
	"fmt"
	"golang.org/x/crypto/ssh"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

var role = "Host"
var in = bufio.NewReader(os.Stdin)

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func ask(s string) string {
	fmt.Print(s + "  > ")
	v, e := in.ReadString('\n')
	if e != nil {
		os.Exit(0)
	}
	return strings.TrimSpace(v)
}
func confirm(s string) {
	if ask(s+"  输入 YES 确认，其他输入退出") != "YES" {
		panic("操作已取消")
	}
}
func sys(p string) string { return filepath.Join(os.Getenv("SystemRoot"), "System32", p) }
func ps(script string) (string, error) {
	b, e := exec.Command(sys(`WindowsPowerShell\v1.0\powershell.exe`), "-NoProfile", "-STA", "-Command", "[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false);"+script).Output()
	return strings.TrimSpace(strings.TrimPrefix(string(b), "\ufeff")), e
}
func pick() string {
	p, e := ps(`Add-Type -AssemblyName System.Windows.Forms;$d=New-Object System.Windows.Forms.FolderBrowserDialog;$d.Description='ProjectLink - Select project folder';$d.ShowNewFolderButton=$false;if($d.ShowDialog() -eq 'OK'){[Console]::Write($d.SelectedPath)}`)
	if e != nil {
		p = strings.Trim(ask("请输入本机项目文件夹绝对路径"), "\"")
	}
	if p == "" {
		panic("已取消")
	}
	return filepath.Clean(p)
}
func share(ip string, k ssh.Signer) {
	s := code(ip, k)
	c := exec.Command(sys("clip.exe"))
	c.Stdin = strings.NewReader(s)
	fmt.Println("\n请私聊发给对方下面一整行配对码（仅含地址和临时公钥）\n" + s)
	if c.Run() == nil {
		fmt.Println("已复制至剪贴板。")
	}
}
func obtain() Peer {
	p, e := parse(ask("粘贴对方本次发来的 PL1 配对码，按回车"))
	must(e)
	return p
}
func localIP() string {
	bin := filepath.Join(os.Getenv("ProgramFiles"), "Tailscale", "tailscale.exe")
	if _, e := os.Stat(bin); e != nil {
		fmt.Println("需要安装 Tailscale 并用各自账号登录。安装后重新打开本工具。")
		if ask("输入 Y 用 Windows 软件包管理器安装 Tailscale，其他输入打开官方下载页") == "Y" {
			installer := exec.Command("winget.exe", "install", "--id", "Tailscale.Tailscale", "--exact", "--source", "winget")
			installer.Stdin = os.Stdin
			installer.Stdout = os.Stdout
			installer.Stderr = os.Stderr
			if installer.Run() == nil {
				fmt.Println("请登录 Tailscale 后重新打开本工具。")
				os.Exit(0)
			}
		}
		{
			exec.Command(sys("rundll32.exe"), "url.dll,FileProtocolHandler", "https://tailscale.com/download/windows").Start()
		}
		panic("未检测到默认路径中的 Tailscale")
	}
	b, e := exec.Command(bin, "ip", "-4").Output()
	ip := strings.TrimSpace(string(b))
	if e != nil || !valid(ip) {
		panic("请打开 Tailscale，确认已登录并连接，再重试")
	}
	fmt.Println("本机 Tailscale 地址", ip)
	return ip
}
func folder(label string) string {
	d, e := os.UserHomeDir()
	must(e)
	base := filepath.Join(d, "ProjectLink")
	must(os.MkdirAll(base, 0700))
	must(checkRoot(base))
	p, e := os.MkdirTemp(base, label+"-")
	must(e)
	return p
}
func open(p string) { exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), p).Start() }
func preview(f Files, skip int, label string) {
	var total int
	var sb strings.Builder
	for _, p := range paths(f) {
		total += len(f[p])
		fmt.Fprintf(&sb, "%8d   %s\r\n", len(f[p]), p)
	}
	fmt.Printf("%s  %d 个文件，%.2f MiB，跳过 %d 个文件或目录。\n", label, len(f), float64(total)/1048576, skip)
	if len(f) < 16 {
		fmt.Print(sb.String())
	} else {
		view(sb.String())
	}
}
func view(s string) {
	p, e := os.CreateTemp("", "PL-preview-*.txt")
	must(e)
	defer os.Remove(p.Name())
	_, e = p.WriteString("\ufeff" + s)
	must(e)
	must(p.Close())
	fmt.Println("请核对清单，关闭记事本后继续。")
	if e = exec.Command(sys("notepad.exe"), p.Name()).Run(); e != nil {
		fmt.Println(s)
	}
}
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || (!unicode.IsControl(r) && !unicode.Is(unicode.Cf, r)) {
			return r
		}
		return -1
	}, s)
}
func host(ip string) {
	fmt.Println("共享端  1/3   请在弹窗中选择项目目录。建议使用去敏后的副本。")
	dir := pick()
	if home, err := os.UserHomeDir(); err == nil && strings.EqualFold(dir, home) {
		panic("不能共享整个用户目录，请选择具体项目")
	}
	files, n, e := scan(dir)
	must(e)
	preview(files, n, dir)
	fmt.Println("此清单中的文件会复制到对方电脑，可能用于 AI 分析。请检查源码、表格和笔记本中的敏感内容。")
	confirm("同意共享以上清单")
	fmt.Println("2/3   默认只收发文件。可选功能会在本机 Docker 中运行对方的 Python 代码（最多 20 次）。")
	image := ""
	if v := ask("直接回车跳过测试，或输入已安装且可信的 pytest 镜像名称"); v != "" {
		image, e = imageID(v)
		must(e)
		confirm("允许在无宿主挂载、无外网的容器中执行测试并回传日志")
	}
	fmt.Println("3/3   请先在 Tailscale 中将此电脑共享给对方，并核实配对码来源。")
	fmt.Println("设备共享可能开放其他服务，请仅允许对方访问 TCP 42327，结束后撤销共享。")
	if ask("输入 Y 打开 Tailscale 设备管理页，已配置请回车") == "Y" {
		exec.Command(sys("rundll32.exe"), "url.dll,FileProtocolHandler", "https://login.tailscale.com/admin/machines").Start()
	}
	peer := obtain()
	fmt.Println("对方地址", peer.IP)
	k := key()
	raw, ch := listen(ip, peer, k)
	defer raw.Close()
	raw.SetDeadline(time.Now().Add(12 * time.Hour))
	fmt.Println("已连接。关闭窗口立即停止收发。有效期最长 12 小时。")
	must(send(ch, Msg{Op: "start", Data: files, Test: image != ""}))
	for count := 0; ; {
		m, e := recv(ch)
		must(e)
		if m.Data == nil {
			panic("缺少文件")
		}
		switch m.Op {
		case "test":
			if image == "" || count >= 20 {
				panic("测试未启用或次数已满")
			}
			count++
			fmt.Println(time.Now().Format("15:04"), "容器测试", count)
			must(send(ch, Msg{Op: "log", Text: testRun(image, m.Data)}))
		case "return":
			out := folder("Review")
			target := filepath.Join(out, "project")
			must(os.Mkdir(target, 0700))
			must(save(target, m.Data))
			report := diff(files, m.Data)
			must(os.WriteFile(filepath.Join(out, "Changes.txt"), []byte("\ufeff"+report), 0600))
			fmt.Println("已收到副本，原项目未改动。请审阅后再运行或合并。\n" + out)
			open(out)
			must(send(ch, Msg{Op: "ok"}))
			raw.SetReadDeadline(time.Now().Add(5 * time.Second))
			recv(ch)
			return
		default:
			panic("未知操作，拒绝执行")
		}
	}
}
func dev(ip string) {
	fmt.Println("开发端  1/2   让对方通过 Tailscale 共享设备。此窗口请保持打开。")
	k := key()
	share(ip, k)
	p := obtain()
	dial := net.Dialer{Timeout: 15 * time.Second, LocalAddr: &net.TCPAddr{IP: net.ParseIP(ip)}}
	raw, e := dial.Dial("tcp4", net.JoinHostPort(p.IP, port))
	if e != nil {
		panic(fmt.Sprintf("无法连接，请检查设备共享、两端在线状态和共享端防火墙。%v", e))
	}
	defer raw.Close()
	ch, e := client(raw, k, p)
	must(e)
	raw.SetDeadline(time.Now().Add(12 * time.Hour))
	m, e := recv(ch)
	must(e)
	if m.Op != "start" || m.Data == nil {
		panic("无效的项目")
	}
	preview(m.Data, 0, "即将接收")
	out := folder("Work")
	dir := filepath.Join(out, "project")
	must(os.Mkdir(dir, 0700))
	must(save(dir, m.Data))
	fmt.Println("2/2   请在本机 Codex 中打开以下文件夹，先审阅再信任项目。\n" + dir)
	guide := "请先阅读 TASK.md（如有），检查项目文件。仅修改当前项目内文本，保护已有工作。不要读取本机其他文件或密钥，不要自动执行项目脚本、安装依赖或推送。交付时列出修改、测试结果和未验证项。"
	if m.Test {
		guide += " 可触发远端测试：当开发者启用自动测试后，在项目根目录创建空文件 PROJECTLINK-TEST。等待新生成的 PROJECTLINK-RESULT.txt 后再读取结果。测试只在对方的临时容器中运行，每次都会发送当前可共享文件。"
	}
	must(os.WriteFile(filepath.Join(out, "Codex.txt"), []byte("\ufeff"+guide), 0600))
	open(out)
	if m.Test && ask("输入 YES 允许 Codex 用标记文件自动提交此目录的文本进行远程测试（最多20次），回车跳过") == "YES" {
		watch(ch, dir)
	}
	if ask("改完后输入 SEND 回传副本并结束，其他输入断开") != "SEND" {
		return
	}
	f, n, e := scan(dir)
	must(e)
	preview(f, n, "即将回传")
	fmt.Println(diff(m.Data, f))
	confirm("发送全部筛选后的项目文件至对方新目录")
	must(send(ch, Msg{Op: "return", Data: f}))
	res, e := recv(ch)
	must(e)
	if res.Op != "ok" {
		panic("未确认接收")
	}
	send(ch, Msg{Op: "ack"})
	fmt.Println("共享端已确认保存。")
}
func watch(ch io.ReadWriter, dir string) {
	fmt.Println("自动测试已启用。输入任意内容并回车退出测试等待，随后可回传。")
	done := make(chan bool)
	go func() { in.ReadString('\n'); close(done) }()
	r, e := os.OpenRoot(dir)
	must(e)
	defer r.Close()
	for i := 0; i < 20; {
		select {
		case <-done:
			return
		case <-time.After(time.Second):
		}
		st, e := r.Lstat("PROJECTLINK-TEST")
		if e != nil || !st.Mode().IsRegular() || badLink(st) {
			continue
		}
		must(r.Remove("PROJECTLINK-TEST"))
		r.Remove("PROJECTLINK-RESULT.txt")
		f, _, e := scan(dir)
		must(e)
		i++
		fmt.Println("已提交容器测试", i)
		must(send(ch, Msg{Op: "test", Data: f}))
		m, e := recv(ch)
		must(e)
		if m.Op != "log" {
			panic("未知返回")
		}
		h, e := r.OpenFile("PROJECTLINK-RESULT.txt", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		must(e)
		_, e = h.WriteString(clean(m.Text))
		h.Close()
		must(e)
		fmt.Println("已写入 PROJECTLINK-RESULT.txt")
	}
	fmt.Println("已达测试上限，按回车继续")
	<-done
}
func main() {
	defer func() {
		if v := recover(); v != nil {
			fmt.Println("\n已停止：", v)
		}
		ask("按回车关闭窗口")
	}()
	fmt.Println("ProjectLink 1.0   |   临时 SSH 项目协作   |   仅与可信联系人配对")
	fmt.Println("当前角色：", role, "（Host 共享端，Dev 开发端）")
	if ask("回车开始，输入 T 可先做本机自检") == "T" {
		selfTest()
		return
	}
	ip := localIP()
	if role == "Host" {
		host(ip)
	} else {
		dev(ip)
	}
}
