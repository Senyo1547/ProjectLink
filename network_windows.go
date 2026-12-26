package main

import (
	"errors"
	"math/bits"
	"net"
	"net/netip"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func wgTransport(c Connection, host bool) (transport, error) {
	if err := c.validateWG(); err != nil {
		return transport{}, err
	}
	local, peer := c.Dev, c.Host
	if host {
		local, peer = peer, local
	}
	iface, err := net.InterfaceByName(c.Tunnel)
	if err != nil {
		return transport{}, errors.New("未找到活动隧道，请先在 WireGuard 启用指定配置，再重新检测")
	}
	idx := uint32(iface.Index)
	t := transport{ip: local, peer: peer}
	t.verify = func() error { return verifyTunnel(c.Tunnel, idx, local, peer) }
	t.control = func(_, _ string, raw syscall.RawConn) error {
		// Windows IP_UNICAST_IF takes the interface index in network byte order.
		const ipUnicastIF = 31
		var sockErr error
		err := raw.Control(func(fd uintptr) {
			sockErr = windows.SetsockoptInt(windows.Handle(fd), windows.IPPROTO_IP, ipUnicastIF, int(bits.ReverseBytes32(idx)))
		})
		if err != nil {
			return err
		}
		return sockErr
	}
	return t, t.check()
}

func verifyTunnel(name string, idx uint32, local, peer string) error {
	row := windows.MibIfRow2{InterfaceIndex: idx}
	if err := windows.GetIfEntry2Ex(windows.MibIfEntryNormalWithoutStatistics, &row); err != nil {
		return err
	}
	desc := windows.UTF16ToString(row.Description[:])
	if windows.UTF16ToString(row.Alias[:]) != name || !(desc == "WireGuard Tunnel" || strings.HasPrefix(desc, "WireGuard Tunnel #")) || row.OperStatus != windows.IfOperStatusUp {
		return errors.New("所选接口不是活动的 WireGuard Tunnel")
	}
	iface, err := net.InterfaceByIndex(int(idx))
	if err != nil {
		return err
	}
	addrs, err := iface.Addrs()
	if err != nil {
		return err
	}
	found := false
	for _, addr := range addrs {
		p, e := netip.ParsePrefix(addr.String())
		if e != nil || !p.Addr().Is4() {
			continue
		}
		if p.String() != local+"/32" {
			return errors.New("隧道应仅配置指定的本机 IPv4 /32 地址")
		}
		found = true
	}
	if !found {
		return errors.New("隧道缺少指定的本机 /32 地址")
	}
	target := netip.MustParseAddr(peer)
	var best uint32
	if err = windows.GetBestInterfaceEx(&windows.SockaddrInet4{Addr: target.As4()}, &best); err != nil || best != idx {
		return errors.New("对端路由不经过指定隧道，已停止连接")
	}
	var table *windows.MibIpForwardTable2
	if err = windows.GetIpForwardTable2(windows.AF_INET, &table); err != nil {
		return err
	}
	defer windows.FreeMibTable(unsafe.Pointer(table))
	return checkRoutes(table.Rows(), idx, netip.MustParseAddr(local), target)
}

func checkRoutes(routes []windows.MibIpForwardRow2, idx uint32, local, peer netip.Addr) error {
	exact := false
	for _, r := range routes {
		p := r.DestinationPrefix
		if p.Prefix.Family != windows.AF_INET {
			continue
		}
		addr := netip.AddrFrom4((*windows.RawSockaddrInet4)(unsafe.Pointer(&p.Prefix)).Addr)
		if addr == peer && p.PrefixLength == 32 {
			if r.InterfaceIndex != idx || r.NextHop.Data[0] != 0 {
				return errors.New("对端 /32 路由冲突")
			}
			exact = true
		} else if r.InterfaceIndex == idx && !(p.PrefixLength == 32 && (addr == local || addr.String() == "255.255.255.255")) && !addr.IsMulticast() {
			return errors.New("隧道包含额外 IPv4 路由，请仅允许对端 /32")
		}
	}
	if !exact {
		return errors.New("缺少对端精确的 /32 路由，请检查 AllowedIPs")
	}
	return nil
}

func (a *App) resolve(c Connection) (transport, error) {
	switch c.Mode {
	case "local":
		return transport{ip: "127.0.0.1"}, nil
	case "wireguard":
		return wgTransport(c, role == "Host")
	case "tailscale":
		ip := a.Network().IP
		if valid(ip) {
			return transport{ip: ip}, nil
		}
		return transport{}, errors.New("未连接 Tailscale，请检查网络")
	default:
		return transport{}, errors.New("未知连接模式")
	}
}

func (a *App) CheckWireGuard(c Connection) (string, error) {
	t, err := wgTransport(c, role == "Host")
	if err != nil {
		return "", err
	}
	return t.ip, nil
}
