package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func until(t *testing.T, s *Session, phase string) State {
	t.Helper()
	for i := 0; i < 500; i++ {
		v := s.state()
		if v.Phase == phase {
			return v
		}
		if v.Phase == "failed" {
			t.Fatalf("session failed: %s", v.Error)
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("expected %s, got %s", phase, s.state().Phase)
	return State{}
}
func TestPairAndReturn(t *testing.T) {
	base := t.TempDir()
	t.Setenv("HOME", base)
	t.Setenv("USERPROFILE", base)
	dir := filepath.Join(base, "original")
	must(os.Mkdir(dir, 0700))
	must(os.WriteFile(filepath.Join(dir, "task.md"), []byte("before"), 0600))
	must(os.WriteFile(filepath.Join(dir, "omit.py"), []byte("not selected"), 0600))
	h, d := newSession("Host"), newSession("Dev")
	defer h.stop()
	defer d.stop()
	_, e := h.scanAt(dir)
	must(e)
	inv, e := h.host(transport{ip: "127.0.0.1"}, []string{"task.md"}, "")
	must(e)
	if d.connect(transport{ip: "100.100.12.9"}, inv) == nil {
		t.Fatal("cross-mode join")
	}
	must(d.connect(transport{ip: "127.0.0.1"}, inv))
	hv, dv := until(t, h, "verify"), until(t, d, "verify")
	if len(hv.Check) != 9 || hv.Check != dv.Check || dv.Path != "" {
		t.Fatal("wrong verification state")
	}
	must(h.action("approve", nil))
	p := until(t, d, "work").Path
	if _, e = os.Stat(filepath.Join(p, "omit.py")); !os.IsNotExist(e) {
		t.Fatal("unchecked file shared")
	}
	if d.action("auto", nil) == nil {
		t.Fatal("unexpected automation")
	}
	must(os.WriteFile(filepath.Join(p, "task.md"), []byte("edited"), 0600))
	must(os.WriteFile(filepath.Join(p, "unchecked.md"), []byte("local only"), 0600))
	l, e := d.scanAt(p)
	must(e)
	if !strings.Contains(l.Diff, "task.md") {
		t.Fatal("missing diff")
	}
	must(os.WriteFile(filepath.Join(p, "task.md"), []byte("edited after preview"), 0600))
	must(d.action("return", []string{"task.md"}))
	received, sent := until(t, h, "done"), until(t, d, "done")
	if received.Count != 1 || sent.Count != received.Count || received.Size != len("edited") || sent.Size != received.Size {
		t.Fatal("incorrect return totals")
	}
	dest := received.Path
	if _, e := os.Stat(filepath.Join(dest, "unchecked.md")); !os.IsNotExist(e) {
		t.Fatal("unchecked file returned")
	}
	b, e := os.ReadFile(filepath.Join(dest, "task.md"))
	must(e)
	if string(b) != "edited" {
		t.Fatal("stale snapshot")
	}
	b, e = os.ReadFile(filepath.Join(dir, "task.md"))
	must(e)
	if string(b) != "before" {
		t.Fatal("original modified")
	}
}
func TestDecline(t *testing.T) {
	h, d := newSession("Host"), newSession("Dev")
	defer h.stop()
	defer d.stop()
	h.preview = Files{"note.md": []byte("do not send")}
	inv, e := h.host(transport{ip: "127.0.0.1"}, []string{"note.md"}, "")
	must(e)
	must(d.connect(transport{ip: "127.0.0.1"}, inv))
	until(t, h, "verify")
	until(t, d, "verify")
	h.stop()
	v := until(t, d, "failed")
	if v.Path != "" || v.Count != 0 {
		t.Fatal("sent before confirmation")
	}
}

func TestReturnRequiresSaveConfirmation(t *testing.T) {
	for _, op := range []string{"", "log", "ack"} {
		t.Run("reply="+op, func(t *testing.T) {
			d := newSession("Dev")
			defer d.stop()
			d.v.Phase = "work"
			d.preview = Files{"note.md": []byte("edited")}
			must(d.action("return", []string{"note.md"}))
			var reply bytes.Buffer
			if op != "" {
				must(send(&reply, Msg{Op: op}))
			}
			ch := struct {
				io.Reader
				io.Writer
			}{&reply, io.Discard}
			if err := d.work(ch, "", nil); err == nil || d.state().Phase == "done" {
				t.Fatal("reported success without the host's save confirmation")
			}
		})
	}
}
