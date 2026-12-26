package main

import (
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPeerPolicy(t *testing.T) {
	c := Connection{Mode: "wireguard", Tunnel: "Office", Host: "10.40.50.1", Dev: "10.40.50.2"}
	must(c.validateWG())
	h := transport{ip: c.Host, peer: c.Dev, verify: func() error { return nil }}
	d := transport{ip: c.Dev, peer: c.Host, verify: h.verify}
	if !h.permits(c.Dev) || !d.permits(c.Host) {
		t.Fatal("pinned pair refused")
	}
	for _, bad := range []string{"127.0.0.1", "10.40.50.3", "8.8.8.8", "100.65.0.2", "::1", "0.0.0.0", "::ffff:10.40.50.2", "10.40.50.2/32", ""} {
		if h.permits(bad) || d.permits(bad) {
			t.Fatal("unexpected peer", bad)
		}
		x := newSession("Dev")
		if x.connect(d, makeInvite(bad, key(), hex.EncodeToString(randBytes(16)))) == nil || x.state().Phase != "idle" {
			t.Fatal("dial initiated", bad)
		}
		x.stop()
		tmp := c
		tmp.Host = bad
		if !private4(bad) && tmp.validateWG() == nil {
			t.Fatal("invalid address", bad)
		}
	}
	for _, name := range []string{"", "..", "bad name", "x\nmode", "x/y", "C:\\x", "{{KEY}}"} {
		tmp := c
		tmp.Tunnel = name
		if tmp.validateWG() == nil {
			t.Fatal("bad tunnel accepted")
		}
	}
	tmp := c
	tmp.Dev = c.Host
	if tmp.validateWG() == nil {
		t.Fatal("duplicate addresses")
	}
	for _, ip := range []string{"100.84.5.4", "127.0.0.1"} {
		if !(transport{ip: ip}).permits(ip) || (transport{ip: ip}).permits(c.Host) {
			t.Fatal("mode isolation")
		}
	}
	d.verify = func() error { return errors.New("route lost") }
	x := newSession("Dev")
	defer x.stop()
	if x.connect(d, makeInvite(c.Host, key(), hex.EncodeToString(randBytes(16)))) == nil {
		t.Fatal("route fallback")
	}
}
func TestDemoRoundTrip(t *testing.T) {
	base := t.TempDir()
	t.Setenv("HOME", base)
	t.Setenv("USERPROFILE", base)
	src, err := filepath.Abs("Demo")
	must(err)
	before, err := os.ReadFile(filepath.Join(src, "demo.py"))
	must(err)
	h, d := newSession("Host"), newSession("Dev")
	defer h.stop()
	defer d.stop()
	_, err = h.scanAt(src)
	must(err)
	loop := transport{ip: "127.0.0.1"}
	inv, err := h.host(loop, []string{"demo.py", "test_demo.py", "TASK.md"}, "")
	must(err)
	must(d.connect(loop, inv))
	hv, dv := until(t, h, "verify"), until(t, d, "verify")
	if hv.Check != dv.Check || dv.Path != "" {
		t.Fatal("unexpected approval state")
	}
	must(h.action("approve", nil))
	copyPath := until(t, d, "work").Path
	fixed := strings.Replace(string(before), "a-b", "a+b", 1)
	if fixed == string(before) {
		t.Fatal("fixture changed")
	}
	must(os.WriteFile(filepath.Join(copyPath, "demo.py"), []byte(fixed), 0600))
	_, err = d.scanAt(copyPath)
	must(err)
	must(d.action("return", []string{"demo.py", "test_demo.py", "TASK.md"}))
	result := until(t, h, "done")
	until(t, d, "done")
	got, err := os.ReadFile(filepath.Join(result.Path, "demo.py"))
	must(err)
	same, err := os.ReadFile(filepath.Join(src, "demo.py"))
	must(err)
	if string(got) != fixed || string(same) != string(before) || !strings.Contains(result.Changes, "demo.py") {
		t.Fatal("unsafe return")
	}
}
func TestKeyFiltering(t *testing.T) {
	for _, txt := range []string{"[Interface]\r\nPrivateKey = test", "presharedkey=123", "  PRIVATEkey=123"} {
		if content([]byte(txt)) {
			t.Fatal("included tunnel secret")
		}
	}
}
