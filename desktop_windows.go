package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed all:frontend/dist
var assets embed.FS

type App struct {
	ctx     context.Context
	mu      sync.Mutex
	current *Session
}
type Network struct {
	Installed bool
	IP        string
}

func (a *App) session() *Session { a.mu.Lock(); defer a.mu.Unlock(); return a.current }
func (a *App) Reset() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.current.stop()
	a.current = newSession(role)
}
func (a *App) Status() State { return a.session().state() }
func (a *App) Check() (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("本机检测失败：%v", p)
		}
	}()
	selfTest()
	return nil
}
func tail() string                 { return filepath.Join(os.Getenv("ProgramFiles"), "Tailscale", "tailscale.exe") }
func hidden(c *exec.Cmd) *exec.Cmd { c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}; return c }
func (a *App) Network() Network {
	var result Network
	if _, e := os.Stat(tail()); e != nil {
		return result
	}
	result.Installed = true
	ctx, cancel := context.WithTimeout(a.ctx, 5*time.Second)
	defer cancel()
	out, e := hidden(exec.CommandContext(ctx, tail(), "ip", "-4")).Output()
	ip := strings.TrimSpace(string(out))
	if e == nil && valid(ip) {
		addrs, _ := net.InterfaceAddrs()
		for _, addr := range addrs {
			if strings.Split(addr.String(), "/")[0] == ip {
				result.IP = ip
				break
			}
		}
	}
	return result
}
func (a *App) Install() error {
	if a.Network().Installed {
		return nil
	}
	ctx, cancel := context.WithTimeout(a.ctx, 4*time.Minute)
	defer cancel()
	path := filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "WindowsApps", "winget.exe")
	e := hidden(exec.CommandContext(ctx, path, "install", "--id", "Tailscale.Tailscale", "--exact", "--source", "winget", "--disable-interactivity")).Run()
	if e != nil && !a.Network().Installed {
		return errors.New("自动安装未完成，请使用官网下载，安装并登录后点击重新检测。")
	}
	return nil
}
func (a *App) Login() error {
	if _, e := os.Stat(tail()); e != nil {
		return e
	}
	ctx, cancel := context.WithTimeout(a.ctx, 3*time.Minute)
	defer cancel()
	if e := hidden(exec.CommandContext(ctx, tail(), "up", "--timeout=150s")).Run(); e != nil {
		return errors.New("请从系统托盘打开 Tailscale 并完成登录，然后重新检测。")
	}
	return nil
}
func (a *App) Link(k string) {
	urls := map[string]string{"download": "https://tailscale.com/download/windows", "share": "https://login.tailscale.com/admin/machines", "acl": "https://tailscale.com/docs/features/sharing", "repo": "https://github.com/Senyo1547/ProjectLink"}
	if u, ok := urls[k]; ok {
		wr.BrowserOpenURL(a.ctx, u)
	}
}
func (a *App) Pick(demo bool) (List, error) {
	s := a.session()
	if role != "Host" {
		return List{}, errors.New("请使用共享端选择项目")
	}
	var dir string
	var e error
	if demo {
		var exe string
		exe, e = os.Executable()
		dir = filepath.Join(filepath.Dir(exe), "Demo")
	} else {
		dir, e = wr.OpenDirectoryDialog(a.ctx, wr.OpenDialogOptions{Title: "选择要共享的项目文件夹"})
	}
	if e != nil || dir == "" {
		return List{}, e
	}
	return s.scanAt(dir)
}
func (a *App) Preview() (List, error) {
	s := a.session()
	if role != "Dev" {
		return List{}, errors.New("请在开发端预览")
	}
	return s.scanAt(s.state().Path)
}
func (a *App) Invite(local bool, names []string, image string) (string, error) {
	s := a.session()
	ip, e := a.address(local)
	if e != nil {
		return "", e
	}
	if image != "" {
		image, e = imageID(image)
		if e != nil {
			return "", e
		}
	}
	return s.host(ip, names, image)
}
func (a *App) address(local bool) (string, error) {
	if local {
		return "127.0.0.1", nil
	}
	ip := a.Network().IP
	if !valid(ip) {
		return "", errors.New("未连接 Tailscale，请检查网络")
	}
	return ip, nil
}
func (a *App) Join(local bool, invite string) error {
	s := a.session()
	ip, e := a.address(local)
	if e != nil {
		return e
	}
	return s.connect(ip, invite)
}
func (a *App) Action(kind string, files []string) error { return a.session().action(kind, files) }
func (a *App) Reveal() error {
	p := a.Status().Path
	if p == "" {
		return errors.New("文件尚未保存")
	}
	return exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), filepath.Dir(p)).Start()
}
func (a *App) Copy(kind string) error {
	v := a.Status()
	data := map[string]string{"invite": v.Invite, "check": v.Check, "path": v.Path, "guide": guide}[kind]
	if kind == "guide" && v.Auto {
		data += " 需要测试时，先删除旧的 PROJECTLINK-RESULT.txt，再在根目录创建空文件 PROJECTLINK-TEST，等待标记消失和新结果出现。每次都会发送当前所有符合条件的文件，最多20次。"
	}
	if data == "" {
		return errors.New("没有可复制的内容")
	}
	return wr.ClipboardSetText(a.ctx, data)
}
func (a *App) Paste() (string, error) {
	str, e := wr.ClipboardGetText(a.ctx)
	if e != nil {
		return "", e
	}
	_, _, e = parseInvite(str)
	if e != nil {
		return "", e
	}
	return strings.TrimSpace(str), nil
}
func main() {
	a := &App{current: newSession(role)}
	ui, _ := fs.Sub(assets, "frontend/dist")
	title := "ProjectLink  ·  " + map[string]string{"Dev": "开发端", "Host": "共享端"}[role]
	e := wails.Run(&options.App{Title: title, Width: 1080, Height: 755, MinWidth: 820, MinHeight: 610,
		BackgroundColour: options.NewRGB(248, 249, 252), AssetServer: &assetserver.Options{Assets: ui},
		Windows:   &windows.Options{Theme: windows.Light, DLLSearchPaths: windows.DLLSearchSystem32},
		OnStartup: func(c context.Context) { a.ctx = c }, OnShutdown: func(c context.Context) { a.session().stop() },
		OnBeforeClose: func(c context.Context) bool {
			v := a.Status()
			if v.Phase == "idle" || v.Phase == "done" || v.Phase == "failed" {
				return false
			}
			res, err := wr.MessageDialog(c, wr.MessageDialogOptions{Type: wr.QuestionDialog, Title: "ProjectLink", Message: "关闭后将断开当前协作，未回传的内容仍保留在本机。确定关闭吗？", Buttons: []string{"Yes", "No"}, DefaultButton: "No", CancelButton: "No"})
			return err == nil && !strings.EqualFold(res, "yes")
		},
		Bind: []interface{}{a}})
	if e != nil {
		println(e.Error())
	}
}
