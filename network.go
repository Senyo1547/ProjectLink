package main

import (
	"errors"
	"net/netip"
	"regexp"
	"syscall"
)

// Connection contains public routing choices only. No WireGuard credentials.
type Connection struct {
	Mode   string
	Tunnel string
	Host   string
	Dev    string
}

type transport struct {
	ip, peer string
	verify   func() error
	control  func(string, string, syscall.RawConn) error
}

func private4(ip string) bool {
	a, e := netip.ParseAddr(ip)
	return e == nil && a.Is4() && a.IsPrivate() && a.String() == ip
}

var tunnelName = regexp.MustCompile("^[a-zA-Z0-9_=+.-]{1,32}$")

func (c Connection) validateWG() error {
	if c.Mode != "wireguard" || !tunnelName.MatchString(c.Tunnel) || c.Tunnel == "." || c.Tunnel == ".." {
		return errors.New("请填写有效的 WireGuard 隧道名")
	}
	if !private4(c.Host) || !private4(c.Dev) || c.Host == c.Dev {
		return errors.New("Host 和 Dev 请填写两个不同的私有 IPv4 地址，不带 /32")
	}
	return nil
}

func (t transport) permits(addr string) bool {
	if t.peer != "" {
		return private4(t.ip) && private4(t.peer) && t.ip != t.peer && addr == t.peer && t.verify != nil
	}
	return isLocal(t.ip) && isLocal(addr) || valid(t.ip) && valid(addr)
}
func (t transport) check() error {
	if t.peer != "" {
		if !t.permits(t.peer) {
			return errors.New("WireGuard 配置不完整")
		}
		return t.verify()
	}
	if !isLocal(t.ip) && !valid(t.ip) {
		return errors.New("网络地址不可用")
	}
	return nil
}
