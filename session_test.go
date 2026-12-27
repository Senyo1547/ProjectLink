package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func until(t *testing.T, s *Session, phase string) State {
	t.Helper()
	return untilReturn(t, s, phase, 0)
}

func untilReturn(t *testing.T, s *Session, phase string, minReturns int) State {
	t.Helper()
	for i := 0; i < 500; i++ {
		v := s.state()
		if v.Phase == phase && v.Returns >= minReturns {
			return v
		}
		if v.Phase == "failed" {
			t.Fatalf("session failed: %s", v.Error)
		}
		time.Sleep(10 * time.Millisecond)
	}
	v := s.state()
	t.Fatalf("expected %s after at least %d returns, got %s after %d", phase, minReturns, v.Phase, v.Returns)
	return State{}
}

func TestCheckpointAndContinue(t *testing.T) {
	base := t.TempDir()
	t.Setenv("HOME", base)
	t.Setenv("USERPROFILE", base)
	h, d := newSession("Host"), newSession("Dev")
	defer h.stop()
	defer d.stop()
	original := Files{"task.md": []byte("original")}
	h.preview = original
	loop := transport{ip: "127.0.0.1"}
	names := []string{"task.md"}
	invite, err := h.host(loop, names, "")
	must(err)
	must(d.connect(loop, invite))
	if until(t, h, "verify").Check != until(t, d, "verify").Check {
		t.Fatal("pairing mismatch")
	}
	must(h.action("approve", nil))
	host, dev := until(t, h, "work"), until(t, d, "work")
	if !dev.CanContinue || dev.Returns != 0 || host.Returns != 0 {
		t.Fatal("new session did not negotiate checkpoints")
	}
	must(os.WriteFile(filepath.Join(dev.Path, "local.md"), []byte("not selected"), 0600))
	reviews := map[string]string{}
	for n := 1; n <= maxCheckpoints+1; n++ {
		content := fmt.Sprintf("revision %d", n)
		if n == 2 {
			content = "original" // Diff must always compare with the initial share.
		}
		file := filepath.Join(dev.Path, "task.md")
		must(os.WriteFile(file, []byte(content), 0600))
		_, err := d.scanAt(dev.Path)
		must(err)
		must(os.WriteFile(file, []byte("changed after preview"), 0600))
		action, phase := "checkpoint", "work"
		if n > maxCheckpoints {
			if d.action("checkpoint", names) == nil {
				t.Fatal("continued beyond the limit")
			}
			action, phase = "return", "done"
		}
		must(d.action(action, names))
		sent := untilReturn(t, d, phase, n)
		saved := untilReturn(t, h, phase, n)
		if sent.Path != dev.Path || sent.Deadline != dev.Deadline || saved.Deadline != host.Deadline {
			t.Fatal("work directory or session deadline changed")
		}
		if sent.CanContinue != (n < maxCheckpoints) || saved.Path == dev.Path || saved.Path == "" {
			t.Fatalf("wrong continuation state or review path after return %d", n)
		}
		want := diff(original, Files{"task.md": []byte(content)})
		for _, v := range []State{sent, saved} {
			if v.Returns != n || v.Count != 1 || v.Size != len(content) || v.Changes != want {
				t.Fatalf("incorrect %s receipt for return %d", v.Role, n)
			}
		}
		report, err := os.ReadFile(filepath.Join(filepath.Dir(saved.Path), "Changes.txt"))
		must(err)
		if strings.TrimPrefix(string(report), "\ufeff") != want {
			t.Fatalf("incorrect report for return %d", n)
		}
		if _, exists := reviews[saved.Path]; exists {
			t.Fatal("reused an earlier review directory")
		}
		reviews[saved.Path] = content
		if d.action("checkpoint", names) == nil || d.action("return", names) == nil {
			t.Fatal("accepted a second send without a fresh preview")
		}
	}
	for dir, want := range reviews {
		got, _, err := scan(dir)
		must(err)
		if len(got) != 1 || string(got["task.md"]) != want {
			t.Fatal("a snapshot changed or included an unselected file")
		}
	}
}

func TestLegacyHostFinalReturn(t *testing.T) {
	d := newSession("Dev")
	defer d.stop()
	d.v.Phase = "work" // A legacy start packet does not advertise CanContinue.
	d.preview = Files{"task.md": []byte("edited")}
	names := []string{"task.md"}
	if d.action("checkpoint", names) == nil || d.state().Phase != "work" {
		t.Fatal("tried to send a checkpoint to a legacy host")
	}
	must(d.action("return", names))
	var reply, request bytes.Buffer
	must(send(&reply, Msg{Op: "ok"}))
	ch := struct {
		io.Reader
		io.Writer
	}{&reply, &request}
	must(d.work(ch, "", nil))
	first, err := recv(&request)
	must(err)
	last, err := recv(&request)
	must(err)
	if first.Op != "return" || first.Sequence != 0 || last.Op != "ack" || request.Len() != 0 {
		t.Fatal("legacy return handshake changed")
	}
	if v := d.state(); v.Phase != "done" || v.Returns != 1 || v.CanContinue {
		t.Fatal("legacy return did not finish")
	}
}

func TestCheckpointRequiresMatchingReceipt(t *testing.T) {
	for _, receipt := range []Msg{{}, {Op: "ok"}, {Op: "saved"}, {Op: "saved", Sequence: 1}, {Op: "saved", Sequence: 3}} {
		t.Run(fmt.Sprintf("%s-%d", receipt.Op, receipt.Sequence), func(t *testing.T) {
			d := newSession("Dev")
			defer d.stop()
			d.v.Phase, d.v.CanContinue = "work", true
			d.v.Returns, d.v.Changes = 1, "last confirmed"
			d.preview = Files{"task.md": []byte("second")}
			names := []string{"task.md"}
			must(d.action("checkpoint", names))
			if d.action("checkpoint", names) == nil || d.action("return", names) == nil {
				t.Fatal("accepted concurrent sends")
			}
			var reply bytes.Buffer
			if receipt.Op != "" {
				must(send(&reply, receipt))
			}
			ch := struct {
				io.Reader
				io.Writer
			}{&reply, io.Discard}
			d.launch(func() error { return d.work(ch, "", nil) })
			v := until(t, d, "failed")
			if v.Returns != 1 || v.Changes != "last confirmed" || v.CanContinue {
				t.Fatal("invalid receipt replaced the last confirmed result")
			}
		})
	}
}

func TestCheckpointRequiresManualPreview(t *testing.T) {
	d := newSession("Dev")
	defer d.stop()
	d.v.Phase, d.v.Testing, d.v.CanContinue = "work", true, true
	d.preview = Files{"task.md": []byte("old")}
	must(d.action("auto", nil))
	if d.action("checkpoint", []string{"task.md"}) == nil {
		t.Fatal("checkpoint while automatic testing enabled")
	}
	must(d.action("auto", nil))
	if d.action("checkpoint", []string{"task.md"}) == nil {
		t.Fatal("preview survived an automatic testing toggle")
	}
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
