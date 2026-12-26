package main

import (
	"encoding/base64"
	"golang.org/x/sys/windows"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"
)

func TestTunnelRoutes(t *testing.T) {
	local, peer := netip.MustParseAddr("10.60.5.2"), netip.MustParseAddr("10.60.5.1")
	row := func(ip netip.Addr, n uint8, id uint32) windows.MibIpForwardRow2 {
		r := windows.MibIpForwardRow2{InterfaceIndex: id}
		r.DestinationPrefix.PrefixLength = n
		p := (*windows.RawSockaddrInet4)(unsafe.Pointer(&r.DestinationPrefix.Prefix))
		p.Family = windows.AF_INET
		p.Addr = ip.As4()
		return r
	}
	ok := row(peer, 32, 9)
	must(checkRoutes([]windows.MibIpForwardRow2{row(local, 32, 9), ok, row(netip.IPv4Unspecified(), 0, 1)}, 9, local, peer))
	for _, list := range [][]windows.MibIpForwardRow2{nil, {row(peer, 32, 2)}, {ok, row(peer, 32, 1)}, {ok, row(netip.IPv4Unspecified(), 0, 9)}, {ok, row(netip.MustParseAddr("10.0.0.0"), 8, 9)}} {
		if checkRoutes(list, 9, local, peer) == nil {
			t.Fatal("bad route allowed")
		}
	}
	a := &App{}
	if _, e := a.resolve(Connection{Mode: "unknown"}); e == nil {
		t.Fatal("fallback")
	}
	if _, e := a.CheckWireGuard(Connection{"wireguard", "NoSuchTestWG", local.String(), peer.String()}); e == nil {
		t.Fatal("missing tunnel accepted")
	}
}
func TestDeploymentKeyFile(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "ProjectLinkWG-public.txt")
	expected := base64.StdEncoding.EncodeToString(randBytes(32))
	must(os.WriteFile(f, []byte(expected), 0600))
	if devPublicKey(dir) != expected {
		t.Fatal("key missing")
	}
	must(os.WriteFile(f, []byte(strings.Repeat("!", 44)), 0600))
	if devPublicKey(dir) != "" {
		t.Fatal("malformed file accepted")
	}
	must(os.WriteFile(f, []byte(expected), 0600))
	must(os.Link(f, filepath.Join(dir, "hardlink")))
	if devPublicKey(dir) != "" {
		t.Fatal("hard link accepted")
	}
}
