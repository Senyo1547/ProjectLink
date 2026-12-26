package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"
)

func selfTest() {
	d, e := os.MkdirTemp("", "PL-check-")
	must(e)
	defer os.RemoveAll(d)
	src, dst := filepath.Join(d, "demo"), filepath.Join(d, "recv")
	must(os.Mkdir(src, 0700))
	must(os.Mkdir(dst, 0700))
	outside := filepath.Join(d, "outside.txt")
	must(os.WriteFile(outside, []byte("outside"), 0600))
	must(os.Link(outside, filepath.Join(src, "hard.txt")))
	must(os.WriteFile(filepath.Join(src, ".env"), []byte("skip"), 0600))
	must(os.WriteFile(filepath.Join(src, "测试.py"), []byte("ok"), 0600))
	files, _, e := scan(src)
	must(e)
	if len(files) != 1 || string(files["测试.py"]) != "ok" || validate(Files{"../bad.txt": {}}) == nil {
		panic("文件边界自检失败")
	}
	fmt.Println("通过  目录筛选、硬链接、越界路径、中文文件名")
	l, e := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	must(e)
	defer l.Close()
	l.SetDeadline(time.Now().Add(10 * time.Second))
	a, b := key(), key()
	done := make(chan error, 1)
	go func() {
		c, e := l.Accept()
		if e != nil {
			done <- e
			return
		}
		defer c.Close()
		ch, e := server(c, b, Peer{"", a.PublicKey()})
		if e != nil {
			done <- e
			return
		}
		c.SetDeadline(time.Now().Add(10 * time.Second))
		if e = send(ch, Msg{Op: "start", Data: files}); e != nil {
			done <- e
			return
		}
		m, e := recv(ch)
		if e == nil && string(m.Data["测试.py"]) != "ok" {
			e = errors.New("内容校验错误")
		}
		done <- e
	}()
	c, e := net.DialTimeout("tcp", l.Addr().String(), 10*time.Second)
	must(e)
	defer c.Close()
	ch, e := client(c, a, Peer{"", b.PublicKey()})
	must(e)
	c.SetDeadline(time.Now().Add(10 * time.Second))
	m, e := recv(ch)
	must(e)
	must(save(dst, m.Data))
	back, _, e := scan(dst)
	must(e)
	must(send(ch, Msg{Op: "return", Data: back}))
	must(<-done)
	fmt.Println("通过  本机 SSH 双向认证、收发测试。未测试公网、Tailscale 或 Docker。")
}
