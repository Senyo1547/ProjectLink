package main

import (
	_ "embed"
	"encoding/base64"
	"errors"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"io"
	"os"
	"path/filepath"
	"strings"
)

//go:embed Host-Setup.txt
var deploymentTemplate string

// Only the dedicated public-key file is eligible. Never read tunnel configs.
func devPublicKey(dir string) string {
	if checkRoot(dir) != nil {
		return ""
	}
	const name = "ProjectLinkWG-public.txt"
	root, err := os.OpenRoot(dir)
	if err != nil {
		return ""
	}
	defer root.Close()
	info, err := root.Lstat(name)
	if err != nil || badLink(info) || !info.Mode().IsRegular() || info.Size() > 46 {
		return ""
	}
	f, err := root.Open(name)
	if err != nil {
		return ""
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !single(f, opened) || !os.SameFile(info, opened) {
		return ""
	}
	b, err := io.ReadAll(io.LimitReader(f, 47))
	if err != nil {
		return ""
	}
	s := strings.TrimRight(string(b), "\r\n")
	key, err := base64.StdEncoding.Strict().DecodeString(s)
	if err != nil || len(key) != 32 || base64.StdEncoding.EncodeToString(key) != s || s == "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=" {
		return ""
	}
	return s
}

func (a *App) CopyDeployment(c Connection) (bool, error) {
	if e := c.validateWG(); e != nil {
		return false, e
	}
	pub := ""
	if role == "Dev" && c.Tunnel == "ProjectLinkWG" {
		if dir, err := os.UserCacheDir(); err == nil && filepath.IsAbs(dir) {
			pub = devPublicKey(filepath.Join(dir, "ProjectLink"))
		}
	}
	if a.ctx == nil {
		return false, errors.New("窗口尚未就绪")
	}
	attached := pub != ""
	if !attached {
		pub = "（请向 Dev 索取公钥后再添加 Peer）"
	}
	text := strings.NewReplacer("{{HOST}}", c.Host, "{{DEV}}", c.Dev, "{{TUNNEL}}", c.Tunnel, "{{KEY}}", pub).Replace(deploymentTemplate)
	return attached, wr.ClipboardSetText(a.ctx, text)
}
