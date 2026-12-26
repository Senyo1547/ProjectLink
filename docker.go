package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

const runner = `import base64,json,sys,pathlib,subprocess
for name,body in json.load(sys.stdin).items():
 p=pathlib.Path(name)
 if p.is_absolute() or '..' in p.parts: raise ValueError('bad path')
 p.parent.mkdir(parents=True,exist_ok=True)
 with p.open('xb') as f: f.write(base64.b64decode(body))
sys.exit(subprocess.call([sys.executable,'-m','pytest','-q','-p','no:cacheprovider']))
`

func dockerBin() string { return `C:\Program Files\Docker\Docker\resources\bin\docker.exe` }
func imageID(name string) (string, error) {
	if !regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_./:@-]{0,180}$`).MatchString(name) {
		return "", errors.New("镜像名称无效")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	b, e := hidden(exec.CommandContext(ctx, dockerBin(), "image", "inspect", "--format", "{{.Id}} {{.Os}} {{len .Config.Volumes}}", name)).Output()
	if e != nil || !regexp.MustCompile(`^sha256:[0-9a-f]{64} linux 0$`).MatchString(strings.TrimSpace(string(b))) {
		return "", errors.New("需要本机已有、不声明 VOLUME 的可信 Linux 镜像，内含 python 和 pytest")
	}
	return strings.Fields(string(b))[0], nil
}
func testRun(parent context.Context, image string, f Files) string {
	if image == "" {
		return "未开放测试"
	}
	ctx, cancel := context.WithTimeout(parent, 130*time.Second)
	defer cancel()
	name := fmt.Sprintf("plink-%d", time.Now().UnixNano())
	cmd := exec.CommandContext(ctx, dockerBin(), "run", "--rm", "--pull=never", "--name", name, "--network=none", "--read-only", "--cap-drop=ALL", "--security-opt=no-new-privileges", "--pids-limit=100", "--cpus=1", "--memory=1g", "--user=65534:65534", "--tmpfs", "/tmp:rw,nosuid,nodev,size=256m,mode=1777", "-w", "/tmp", "-e", "HOME=/tmp", "-e", "PYTHONDONTWRITEBYTECODE=1", "-i", "--entrypoint", "python", image, "-I", "-c", runner)
	cmd.Stdin = bytes.NewReader(encode(f))
	out, e := cmd.StdoutPipe()
	if e != nil {
		return e.Error()
	}
	cmd.Stderr = cmd.Stdout
	if e = hidden(cmd).Start(); e != nil {
		return e.Error()
	}
	b, _ := io.ReadAll(io.LimitReader(out, 64000))
	if len(b) >= 64000 {
		cancel()
	}
	e = cmd.Wait()
	if ctx.Err() != nil {
		cleanup, stop := context.WithTimeout(context.Background(), 8*time.Second)
		defer stop()
		hidden(exec.CommandContext(cleanup, dockerBin(), "rm", "-f", name)).Run()
		return "停止：超时或日志达到 64 KB。\n" + string(b)
	}
	return fmt.Sprintf("exit=%d\n%s", cmd.ProcessState.ExitCode(), b)
}
