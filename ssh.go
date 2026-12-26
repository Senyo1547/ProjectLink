package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/crypto/ssh"
	"io"
	"net"
	"strings"
	"time"
)

type Peer struct {
	IP  string
	Key ssh.PublicKey
}

const port = "42327"
const channel = "projectlink-v1"

func valid(ip string) bool {
	_, n, _ := net.ParseCIDR("100.64.0.0/10")
	a := net.ParseIP(ip)
	return a != nil && a.To4() != nil && a.String() == ip && n.Contains(a)
}
func key() ssh.Signer {
	_, p, e := ed25519.GenerateKey(rand.Reader)
	must(e)
	k, e := ssh.NewSignerFromKey(p)
	must(e)
	return k
}
func code(ip string, k ssh.Signer) string {
	return "PL1/" + ip + "/" + base64.RawURLEncoding.EncodeToString(k.PublicKey().Marshal())
}
func parse(s string) (Peer, error) {
	a := strings.Split(s, "/")
	if len(a) != 3 || a[0] != "PL1" || !valid(a[1]) {
		return Peer{}, errors.New("配对码格式错误")
	}
	b, e := base64.RawURLEncoding.DecodeString(a[2])
	if e != nil {
		return Peer{}, e
	}
	k, e := ssh.ParsePublicKey(b)
	if e != nil || k.Type() != ssh.KeyAlgoED25519 {
		return Peer{}, errors.New("公钥错误")
	}
	return Peer{a[1], k}, nil
}
func server(raw net.Conn, k ssh.Signer, p Peer) (ssh.Channel, error) {
	cfg := &ssh.ServerConfig{MaxAuthTries: 2, PublicKeyCallback: func(m ssh.ConnMetadata, pk ssh.PublicKey) (*ssh.Permissions, error) {
		if m.User() != "project" || !bytes.Equal(pk.Marshal(), p.Key.Marshal()) {
			return nil, errors.New("未知设备")
		}
		return nil, nil
	}}
	cfg.AddHostKey(k)
	raw.SetDeadline(time.Now().Add(15 * time.Second))
	c, chans, req, e := ssh.NewServerConn(raw, cfg)
	if e != nil {
		return nil, e
	}
	go ssh.DiscardRequests(req)
	next, ok := <-chans
	if !ok || next.ChannelType() != channel {
		c.Close()
		return nil, errors.New("仅接受项目传输通道")
	}
	ch, r, e := next.Accept()
	if e == nil {
		go ssh.DiscardRequests(r)
		raw.SetDeadline(time.Time{})
	}
	return ch, e
}
func client(raw net.Conn, k ssh.Signer, p Peer) (ssh.Channel, error) {
	cfg := &ssh.ClientConfig{User: "project", Auth: []ssh.AuthMethod{ssh.PublicKeys(k)}, HostKeyCallback: ssh.FixedHostKey(p.Key)}
	raw.SetDeadline(time.Now().Add(15 * time.Second))
	c, channels, r, e := ssh.NewClientConn(raw, raw.RemoteAddr().String(), cfg)
	if e != nil {
		return nil, e
	}
	cl := ssh.NewClient(c, channels, r)
	ch, req, e := cl.OpenChannel(channel, nil)
	if e == nil {
		go ssh.DiscardRequests(req)
		raw.SetDeadline(time.Time{})
	}
	return ch, e
}

type Msg struct {
	Op   string
	Data Files
	Text string
	Test bool
}

func send(w io.Writer, m Msg) error {
	b, e := json.Marshal(m)
	if e != nil {
		return e
	}
	if len(b) > 48<<20 {
		return errors.New("数据包过大")
	}
	if e = binary.Write(w, binary.BigEndian, uint32(len(b))); e != nil {
		return e
	}
	_, e = w.Write(b)
	return e
}
func recv(r io.Reader) (Msg, error) {
	var n uint32
	var m Msg
	if e := binary.Read(r, binary.BigEndian, &n); e != nil {
		return m, e
	}
	if n > 48<<20 {
		return m, errors.New("拒绝过大的数据包")
	}
	b := make([]byte, n)
	if _, e := io.ReadFull(r, b); e != nil {
		return m, e
	}
	if e := json.Unmarshal(b, &m); e != nil {
		return m, e
	}
	if m.Data != nil {
		if e := validate(m.Data); e != nil {
			return m, e
		}
	}
	return m, nil
}
func listen(ip string, p Peer, k ssh.Signer) (net.Conn, ssh.Channel) {
	l, e := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.ParseIP(ip), Port: 42327})
	must(e)
	defer l.Close()
	l.SetDeadline(time.Now().Add(15 * time.Minute))
	share(ip, k)
	fmt.Println("等待配对，15 分钟内有效。只接收来自", p.IP, "的指定公钥。")
	for {
		c, e := l.AcceptTCP()
		must(e)
		if c.RemoteAddr().(*net.TCPAddr).IP.String() == p.IP {
			ch, e := server(c, k, p)
			if e == nil {
				return c, ch
			}
			fmt.Println("配对失败，请核对双方配对码")
		}
		c.Close()
	}
}
