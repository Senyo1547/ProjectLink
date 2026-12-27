package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
)

var role = "Host"

func must(e error) {
	if e != nil {
		panic(e)
	}
}

type Entry struct {
	Name string
	Size int
}
type List struct {
	Path    string
	Entries []Entry
	Skipped int
	Diff    string
}
type State struct {
	Role, Phase, IP, Peer, Invite, Check, Error, Path, Changes, Log string
	Count, Size, Tests, Returns                                     int
	Deadline                                                        int64
	Testing, Auto, CanContinue                                      bool
}

// Session owns the temporary keys, approved snapshot and a single SSH connection.
type Session struct {
	mu                sync.Mutex
	v                 State
	ctx               context.Context
	cancel            context.CancelFunc
	listener          *net.TCPListener
	conn              net.Conn
	approve           chan struct{}
	commands          chan command
	original, preview Files
}
type command struct {
	kind  string
	files Files
}

func newSession(r string) *Session {
	ctx, c := context.WithCancel(context.Background())
	return &Session{v: State{Role: r, Phase: "idle"}, ctx: ctx, cancel: c, approve: make(chan struct{}, 1), commands: make(chan command, 1)}
}
func (s *Session) state() State { s.mu.Lock(); defer s.mu.Unlock(); return s.v }
func (s *Session) edit(f func(*State)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ctx.Err() == nil {
		f(&s.v)
	}
}
func (s *Session) stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cancel()
	if s.listener != nil {
		s.listener.Close()
	}
	if s.conn != nil {
		s.conn.Close()
	}
	s.original = nil
	s.preview = nil
}
func (s *Session) fail(err error) {
	s.edit(func(v *State) {
		v.Phase = "failed"
		v.CanContinue = false
		v.Invite = ""
		v.Error = err.Error()
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			v.Error = "对方已断开。请双方重新配对，已保存的副本仍在本机。"
		}
	})
	s.stop()
}
func (s *Session) launch(run func() error) {
	go func() {
		defer func() {
			if p := recover(); p != nil {
				s.fail(fmt.Errorf("任务中断：%v", p))
			}
		}()
		if e := run(); e != nil {
			s.fail(e)
		} else {
			s.stop()
		}
	}()
}
func (s *Session) bind(c net.Conn) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ctx.Err() != nil {
		c.Close()
		return context.Canceled
	}
	s.conn = c
	return nil
}
func folder(label string, f Files, notes, filename string) (string, error) {
	d, e := os.UserHomeDir()
	if e != nil {
		return "", e
	}
	base := filepath.Join(d, "ProjectLink")
	if e = os.MkdirAll(base, 0700); e != nil {
		return "", e
	}
	if e = checkRoot(base); e != nil {
		return "", e
	}
	out, e := os.MkdirTemp(base, label+"-")
	if e != nil {
		return "", e
	}
	target := filepath.Join(out, "project")
	if e = os.Mkdir(target, 0700); e != nil {
		return "", e
	}
	if e = save(target, f); e != nil {
		return "", e
	}
	if e = os.WriteFile(filepath.Join(out, filename), []byte("\ufeff"+notes), 0600); e != nil {
		return "", e
	}
	return target, nil
}
func describe(path string, f Files, n int) List {
	l := List{Path: path, Skipped: n}
	for _, k := range paths(f) {
		l.Entries = append(l.Entries, Entry{k, len(f[k])})
	}
	return l
}
func (s *Session) scanAt(dir string) (List, error) {
	dir = filepath.Clean(dir)
	if h, e := os.UserHomeDir(); e == nil && strings.EqualFold(h, dir) {
		return List{}, errors.New("请选项目子目录，不能共享整个用户目录")
	}
	f, n, e := scan(dir)
	if e != nil {
		return List{}, e
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.v.Role == "Host" && s.v.Phase != "idle" || s.v.Role == "Dev" && (s.v.Phase != "work" || dir != s.v.Path || s.v.Auto) {
		return List{}, errors.New("当前状态不允许扫描")
	}
	s.preview = f
	l := describe(dir, f, n)
	if s.v.Role == "Dev" {
		l.Diff = diff(s.original, f)
	}
	return l, nil
}

// Caller holds s.mu. Select only bytes from the exact snapshot shown in the UI.
func (s *Session) choose(names []string) (Files, error) {
	out := Files{}
	for _, p := range names {
		b, ok := s.preview[p]
		if !ok {
			return nil, errors.New("清单已变化，请重新扫描")
		}
		out[p] = b
	}
	return out, validate(out)
}
func volume(v *State, f Files) {
	v.Count = len(f)
	v.Size = 0
	for _, b := range f {
		v.Size += len(b)
	}
}

// Bound the number of Review directories per approval. A final return is
// always available, even after the last intermediate snapshot.
const maxCheckpoints = 20

func recordReturn(v *State, f Files, report string, final bool) {
	v.Returns++
	v.Changes = report
	volume(v, f)
	v.CanContinue = v.CanContinue && !final && v.Returns < maxCheckpoints
	v.Phase = "work"
	if final {
		v.Phase = "done"
	}
}

func isLocal(ip string) bool { return ip == "127.0.0.1" }
func makeInvite(ip string, k ssh.Signer, nonce string) string {
	return "PL2/" + ip + "/" + base64.RawURLEncoding.EncodeToString(k.PublicKey().Marshal()) + "/" + nonce
}
func parseInvite(value string) (Peer, string, error) {
	x := strings.Split(strings.TrimSpace(value), "/")
	bad := errors.New("请粘贴完整的 PL2 邀请码，双方需使用图形版")
	if len(x) != 4 || x[0] != "PL2" || len(value) > 240 || (!valid(x[1]) && !isLocal(x[1]) && !private4(x[1])) {
		return Peer{}, "", bad
	}
	b, e := base64.RawURLEncoding.DecodeString(x[2])
	if e != nil {
		return Peer{}, "", bad
	}
	k, e := ssh.ParsePublicKey(b)
	if e != nil || k.Type() != ssh.KeyAlgoED25519 {
		return Peer{}, "", bad
	}
	n, e := hex.DecodeString(x[3])
	if e != nil || len(n) != 16 {
		return Peer{}, "", bad
	}
	return Peer{x[1], k}, x[3], nil
}
func shortID(c ssh.Conn) string {
	b := c.SessionID()
	return strings.ToUpper(fmt.Sprintf("%x %x", b[:2], b[2:4]))
}

const chName = "projectlink-v2"

func (s *Session) host(link transport, names []string, img string) (string, error) {
	ip := link.ip
	if err := link.check(); err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.v.Role != "Host" || s.v.Phase != "idle" || s.ctx.Err() != nil {
		return "", errors.New("请先结束之前的会话")
	}
	f, e := s.choose(names)
	if e != nil {
		return "", e
	}
	k := key()
	nonce := hex.EncodeToString(randBytes(16))
	l, e := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.ParseIP(ip), Port: 42327})
	if e != nil {
		return "", fmt.Errorf("无法监听 TCP 42327，请检查网络或关闭其他共享端：%w", e)
	}
	end := time.Now().Add(15 * time.Minute)
	l.SetDeadline(end)
	s.listener = l
	s.v.Phase = "waiting"
	s.v.IP = ip
	s.v.Deadline = end.Unix()
	s.v.Invite = makeInvite(ip, k, nonce)
	s.v.Testing = img != ""
	volume(&s.v, f)
	s.preview = nil
	s.launch(func() error { return s.serve(l, k, nonce, f, img, link) })
	return s.v.Invite, nil
}
func randBytes(n int) []byte {
	b := make([]byte, n)
	_, e := rand.Read(b)
	must(e)
	return b
}

// The invitation nonce gates the handshake. File transfer also requires host approval
// after comparing the out-of-band check value derived from the SSH session ID.
func (s *Session) serve(l *net.TCPListener, k ssh.Signer, nonce string, f Files, img string, link transport) error {
	cfg := &ssh.ServerConfig{MaxAuthTries: 2, PublicKeyCallback: func(m ssh.ConnMetadata, p ssh.PublicKey) (*ssh.Permissions, error) {
		if m.User() != nonce || p.Type() != ssh.KeyAlgoED25519 {
			return nil, errors.New("未通过邀请验证")
		}
		return nil, nil
	}}
	cfg.AddHostKey(k)
	for {
		raw, e := l.AcceptTCP()
		if e != nil {
			return errors.New("邀请已失效，请重新生成邀请")
		}
		addr := raw.RemoteAddr().(*net.TCPAddr).IP.String()
		if !link.permits(addr) {
			raw.Close()
			continue
		}
		if e = link.check(); e != nil {
			raw.Close()
			return e
		}
		if e = s.bind(raw); e != nil {
			return e
		}
		raw.SetDeadline(time.Now().Add(12 * time.Second))
		c, chans, req, e := ssh.NewServerConn(raw, cfg)
		if e != nil {
			raw.Close()
			continue
		}
		go ssh.DiscardRequests(req)
		n, ok := <-chans
		if !ok || n.ChannelType() != chName {
			c.Close()
			continue
		}
		ch, rr, e := n.Accept()
		if e != nil {
			c.Close()
			continue
		}
		go ssh.DiscardRequests(rr)
		l.Close()
		defer raw.Close()
		end := time.Now().Add(3 * time.Minute)
		raw.SetDeadline(end)
		s.edit(func(v *State) {
			v.Phase = "verify"
			v.Peer = addr
			v.Check = shortID(c)
			v.Invite = ""
			v.Deadline = end.Unix()
		})
		select {
		case <-s.ctx.Done():
			return context.Canceled
		case <-time.After(time.Until(end)):
			return errors.New("核对超时，请重新配对")
		case <-s.approve:
		}
		if e = link.check(); e != nil {
			return e
		}
		end = time.Now().Add(12 * time.Hour)
		raw.SetDeadline(end)
		s.edit(func(v *State) { v.Phase = "sending"; v.Deadline = end.Unix() })
		if e = send(ch, Msg{Op: "start", Data: f, Test: img != "", CanContinue: true}); e != nil {
			return e
		}
		s.edit(func(v *State) { v.Phase = "work" })
		for count := 0; ; {
			m, e := recv(ch)
			if e != nil {
				return e
			}
			if len(m.Data) == 0 {
				return errors.New("缺少文件")
			}
			switch m.Op {
			case "test":
				if img == "" || count >= 20 {
					return errors.New("未启用测试或次数已满")
				}
				count++
				s.edit(func(v *State) { v.Phase = "testing"; v.Tests = count })
				log := testRun(s.ctx, img, m.Data)
				if e = send(ch, Msg{Op: "log", Text: log}); e != nil {
					return e
				}
				s.edit(func(v *State) { v.Phase = "work"; v.Log = log })
			case "checkpoint", "return":
				final := m.Op == "return"
				if !final && (m.Sequence != s.state().Returns+1 || m.Sequence > maxCheckpoints) {
					return errors.New("回传序号无效或已达到连续回传上限")
				}
				report := diff(f, m.Data)
				dir, e := folder("Review", m.Data, report, "Changes.txt")
				if e != nil {
					return e
				}
				s.edit(func(v *State) {
					v.Path = dir
					recordReturn(v, m.Data, report, final)
				})
				if !final {
					if e = send(ch, Msg{Op: "saved", Sequence: m.Sequence}); e != nil {
						return e
					}
					continue
				}
				// Keep the final ok/ack exchange compatible with older Dev clients.
				if send(ch, Msg{Op: "ok"}) == nil {
					raw.SetReadDeadline(time.Now().Add(5 * time.Second))
					recv(ch)
				}
				return nil
			default:
				return errors.New("未授权的请求")
			}
		}
	}
}
func (s *Session) connect(link transport, invite string) error {
	ip := link.ip
	if err := link.check(); err != nil {
		return err
	}
	p, nonce, e := parseInvite(invite)
	if e != nil {
		return e
	}
	if !link.permits(p.IP) {
		return errors.New("邀请地址与连接模式或指定的 Host 不匹配")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.v.Phase != "idle" || s.v.Role != "Dev" || s.ctx.Err() != nil {
		return errors.New("请先结束之前的会话")
	}
	s.v.Phase = "connecting"
	s.v.IP = ip
	s.v.Peer = p.IP
	s.launch(func() error {
		dial := net.Dialer{Control: link.control, Timeout: 12 * time.Second, LocalAddr: &net.TCPAddr{IP: net.ParseIP(ip)}}
		raw, e := dial.DialContext(s.ctx, "tcp4", net.JoinHostPort(p.IP, port))
		if e != nil {
			return errors.New("未连到共享端。请核对邀请码、网络和 TCP 42327 防火墙规则。")
		}
		if e = s.bind(raw); e != nil {
			return e
		}
		defer raw.Close()
		if e = link.check(); e != nil {
			return e
		}
		raw.SetDeadline(time.Now().Add(12 * time.Second))
		cfg := &ssh.ClientConfig{User: nonce, Auth: []ssh.AuthMethod{ssh.PublicKeys(key())}, HostKeyCallback: ssh.FixedHostKey(p.Key)}
		c, channels, r, e := ssh.NewClientConn(raw, raw.RemoteAddr().String(), cfg)
		if e != nil {
			return errors.New("SSH 身份核对失败，请使用最新邀请码")
		}
		cl := ssh.NewClient(c, channels, r)
		ch, req, e := cl.OpenChannel(chName, nil)
		if e != nil {
			return e
		}
		go ssh.DiscardRequests(req)
		end := time.Now().Add(3 * time.Minute)
		raw.SetDeadline(end.Add(time.Minute))
		s.edit(func(v *State) { v.Phase = "verify"; v.Check = shortID(c); v.Deadline = end.Unix() })
		m, e := recv(ch)
		if e != nil {
			return e
		}
		if m.Op != "start" || len(m.Data) == 0 {
			return errors.New("未收到有效快照")
		}
		end = time.Now().Add(12 * time.Hour)
		raw.SetDeadline(end)
		dir, e := folder("Work", m.Data, guide, "Codex.txt")
		if e != nil {
			return e
		}
		s.mu.Lock()
		s.original = m.Data
		s.mu.Unlock()
		s.edit(func(v *State) {
			v.Phase = "work"
			v.Path = dir
			v.Testing = m.Test
			v.CanContinue = m.CanContinue
			v.Deadline = end.Unix()
			volume(v, m.Data)
		})
		gone := make(chan struct{})
		go func() { cl.Wait(); close(gone) }()
		return s.work(ch, dir, gone)
	})
	return nil
}

const guide = "请阅读 TASK.md（如有），先审查收到的项目，仅处理当前项目内已确认的任务。不要读取其他目录、密钥或自动运行未审阅脚本。完成后列出改动、实际测试与未验证项。"

func (s *Session) work(ch io.ReadWriter, dir string, gone <-chan struct{}) error {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		var cmd command
		select {
		case <-gone:
			return io.EOF
		case <-s.ctx.Done():
			return context.Canceled
		case cmd = <-s.commands:
		case <-tick.C:
			v := s.state()
			if !v.Auto || v.Phase != "work" || v.Tests >= 20 {
				continue
			}
			r, e := os.OpenRoot(dir)
			if e != nil {
				return e
			}
			st, e := r.Lstat("PROJECTLINK-TEST")
			if e != nil || !st.Mode().IsRegular() || badLink(st) {
				r.Close()
				continue
			}
			e = r.Remove("PROJECTLINK-TEST")
			r.Close()
			if e != nil {
				return e
			}
			files, _, e := scan(dir)
			if e != nil {
				return e
			}
			s.mu.Lock()
			if !s.v.Auto || s.v.Phase != "work" {
				s.mu.Unlock()
				continue
			}
			s.v.Phase = "testing"
			s.mu.Unlock()
			cmd = command{"test", files}
		}
		request := Msg{Op: cmd.kind, Data: cmd.files}
		if cmd.kind == "checkpoint" {
			request.Sequence = s.state().Returns + 1
		}
		if e := send(ch, request); e != nil {
			return e
		}
		res, e := recv(ch)
		if e != nil {
			return e
		}
		if cmd.kind == "checkpoint" || cmd.kind == "return" {
			final := cmd.kind == "return"
			if final {
				if res.Op != "ok" {
					return errors.New("对方未确认保存")
				}
				send(ch, Msg{Op: "ack"})
			} else if res.Op != "saved" || res.Sequence != request.Sequence {
				return errors.New("对方未确认保存")
			}
			s.edit(func(v *State) {
				recordReturn(v, cmd.files, diff(s.original, cmd.files), final)
			})
			if final {
				return nil
			}
			continue
		}
		if res.Op != "log" || len(res.Text) > 256000 {
			return errors.New("测试返回无效")
		}
		if s.state().Auto {
			if e = writeLog(dir, res.Text); e != nil {
				return e
			}
		}
		s.edit(func(v *State) {
			v.Tests++
			v.Log = res.Text
			v.Phase = "work"
			if v.Tests >= 20 {
				v.Auto = false
			}
		})
	}
}
func writeLog(dir, log string) error {
	r, e := os.OpenRoot(dir)
	if e != nil {
		return e
	}
	defer r.Close()
	n := "PROJECTLINK-RESULT.txt"
	if i, e := r.Lstat(n); e == nil {
		if !i.Mode().IsRegular() || badLink(i) {
			return errors.New("日志路径冲突")
		}
		if e = r.Remove(n); e != nil {
			return e
		}
	}
	h, e := r.OpenFile(n, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer h.Close()
	_, e = h.WriteString(log)
	return e
}
func (s *Session) action(kind string, names []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := &s.v
	if s.ctx.Err() != nil {
		return errors.New("本次连接已结束")
	}
	if v.Role == "Host" && v.Phase == "verify" && kind == "approve" {
		v.Phase = "sending"
		s.approve <- struct{}{}
		return nil
	}
	if v.Role != "Dev" || v.Phase != "work" {
		return errors.New("请等待当前操作完成")
	}
	if kind == "auto" && v.Testing && v.Tests < 20 {
		v.Auto = !v.Auto
		s.preview = nil
		return nil
	}
	if v.Auto {
		return errors.New("请先关闭自动测试")
	}
	f, e := s.choose(names)
	if e != nil {
		return e
	}
	switch kind {
	case "checkpoint", "return":
		if kind == "checkpoint" && (!v.CanContinue || v.Returns >= maxCheckpoints) {
			return errors.New("共享端不支持连续回传或次数已满，仍可回传并结束")
		}
		v.Phase = "sending"
	case "test":
		if !v.Testing || v.Tests >= 20 {
			return errors.New("测试不可用")
		}
		v.Phase = "testing"
	default:
		return errors.New("无效操作")
	}
	s.commands <- command{kind, f}
	s.preview = nil
	return nil
}
