package main

import (
	"bytes"
	"errors"
	"golang.org/x/crypto/ssh"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestBoundary(t *testing.T) {
	d := t.TempDir()
	root := filepath.Join(d, "work")
	os.Mkdir(root, 0700)
	outside := filepath.Join(d, "note.txt")
	must(os.WriteFile(outside, []byte("outside"), 0600))
	if err := os.Symlink(outside, filepath.Join(root, "link.txt")); err != nil {
		if runtime.GOOS != "windows" || !errors.Is(err, syscall.Errno(1314)) {
			t.Fatal(err)
		}
		// A directory junction exercises reparse-point confinement without SeCreateSymbolicLinkPrivilege.
		cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe"), "/d", "/c", "mklink", "/J", "work\\dir", ".")
		cmd.Dir = d
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatal(err, string(out))
		}
		t.Log("Windows: tested an NTFS junction and hard link, symlink privilege unavailable")
	} else {
		must(os.Symlink(d, filepath.Join(root, "dir")))
	}
	must(os.Link(outside, filepath.Join(root, "hard.txt")))
	for _, s := range []string{"数据.py", ".env", "credentials.json", "auth.json", "key.pem", "test.exe", "PROJECTLINK-TEST", "token.json"} {
		must(os.WriteFile(filepath.Join(root, s), []byte("ok"), 0600))
	}
	f, _, e := scan(root)
	if e != nil || len(f) != 1 || string(f["数据.py"]) != "ok" {
		t.Fatal(f, e)
	}
	for _, p := range []string{"../note.txt", "C:/file.py", "x/../out.txt", "x/./test.py", "a\\b.py", "file:ADS.py", "NUL.txt", "//server/name.py", "/abs.py", "abc./foo.py", ".git/config", "bad\x00.py", "x\n.py", "x/.venv/main.py"} {
		if validate(Files{p: {}}) == nil {
			t.Fatal(p)
		}
	}
	if save(root, f) == nil {
		t.Fatal("overwrote file")
	}
	if save(root, Files{"dir/note2.txt": {}}) == nil {
		t.Fatal("junction escape")
	}
	if _, e = os.Stat(filepath.Join(d, "note2.txt")); !os.IsNotExist(e) {
		t.Fatal("outside write")
	}
}
func TestSSH(t *testing.T) {
	for _, mode := range []string{"valid", "client-key", "server-key", "shell"} {
		t.Run(mode, func(t *testing.T) {
			l, e := net.Listen("tcp", "127.0.0.1:0")
			must(e)
			defer l.Close()
			a, b := key(), key()
			pa, e := parse(code("100.71.0.1", a))
			must(e)
			pb, e := parse(code("100.71.0.2", b))
			must(e)
			if mode == "client-key" {
				a = key()
			}
			if mode == "server-key" {
				b = key()
			}
			done := make(chan error, 1)
			go func() {
				raw, e := l.Accept()
				if e != nil {
					done <- e
					return
				}
				defer raw.Close()
				s, e := server(raw, b, pa)
				if e != nil {
					done <- e
					return
				}
				defer s.Close()
				orig := Files{"src/code.py": []byte("print(1)"), "notes.txt": bytes.Repeat([]byte("a"), 2<<20)}
				if e = send(s, Msg{Op: "start", Data: orig}); e != nil {
					done <- e
					return
				}
				m, e := recv(s)
				if e == nil && m.Op == "return" && string(m.Data["src/code.py"]) == "print(2)" {
					done <- send(s, Msg{Op: "ok"})
				} else {
					done <- net.ErrClosed
				}
			}()
			raw, e := net.Dial("tcp", l.Addr().String())
			must(e)
			defer raw.Close()
			if mode == "shell" {
				raw.SetDeadline(time.Now().Add(time.Second * 4))
				c, r, q, e := ssh.NewClientConn(raw, l.Addr().String(), &ssh.ClientConfig{User: "project", Auth: []ssh.AuthMethod{ssh.PublicKeys(a)}, HostKeyCallback: ssh.FixedHostKey(pb.Key)})
				must(e)
				cl := ssh.NewClient(c, r, q)
				if _, e = cl.NewSession(); e == nil {
					t.Fatal("shell allowed")
				}
				if <-done == nil {
					t.Fatal("accepted shell")
				}
				return
			}
			s, e := client(raw, a, pb)
			if mode != "valid" {
				if e == nil {
					t.Fatal("wrong key accepted")
				}
				raw.Close()
				if <-done == nil {
					t.Fatal("server accepted")
				}
				return
			}
			must(e)
			m, e := recv(s)
			must(e)
			d := t.TempDir()
			must(save(d, m.Data))
			f, _, e := scan(d)
			must(e)
			if !reflect.DeepEqual(f, m.Data) {
				t.Fatal("inconsistent copy")
			}
			f["src/code.py"] = []byte("print(2)")
			must(send(s, Msg{Op: "return", Data: f}))
			ack, e := recv(s)
			must(e)
			if ack.Op != "ok" {
				t.Fatal("ack")
			}
			must(<-done)
		})
	}
}
func TestRunner(t *testing.T) {
	if os.Getenv("PL_PYTEST") == "" {
		t.Skip("PL_PYTEST unset")
	}
	f := Files{"test_example.py": []byte("def test_ok(): assert 1+1==2")}
	cmd := exec.Command("python", "-I", "-c", runner)
	cmd.Dir = t.TempDir()
	cmd.Stdin = bytes.NewReader(encode(f))
	b, e := cmd.CombinedOutput()
	if e != nil || !strings.Contains(string(b), "1 passed") {
		t.Fatal(e, string(b))
	}
}
func TestSelf(t *testing.T) { selfTest() }
