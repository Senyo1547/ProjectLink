package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxSize = 32 << 20
const maxFile = 3 << 20
const maxCount = 4000

type Files map[string][]byte

func paths(f Files) []string {
	a := make([]string, 0, len(f))
	for k := range f {
		a = append(a, k)
	}
	sort.Strings(a)
	return a
}
func safe(p string) bool {
	if p == "" || len(p) > 220 || !utf8.ValidString(p) || strings.ContainsAny(p, "\\:*?\"<>|") || !filepath.IsLocal(filepath.FromSlash(p)) {
		return false
	}
	for _, c := range p {
		if unicode.IsControl(c) || unicode.Is(unicode.Cf, c) {
			return false
		}
	}
	for _, s := range strings.Split(strings.ToLower(p), "/") {
		if s == "" || strings.HasPrefix(s, ".") || strings.HasSuffix(s, ".") || strings.TrimSpace(s) != s {
			return false
		}
		base := strings.TrimSpace(strings.Split(s, ".")[0])
		switch base {
		case "nul", "aux", "con", "prn", "conin$", "conout$":
			return false
		}
		if len(base) == 4 && (strings.HasPrefix(base, "com") || strings.HasPrefix(base, "lpt")) {
			return false
		}
		switch s {
		case "node_modules", "venv", "env", "__pycache__", "dist", "build", "target", "vendor", "desktop.ini", "id_rsa", "id_ed25519", "projectlink-test", "projectlink-result.txt":
			return false
		}
		for _, needle := range []string{"secret", "credential", "password", "token.json", "private_key", "apikey", "api_key", "auth.json", "kubeconfig"} {
			if strings.Contains(s, needle) {
				return false
			}
		}
	}
	return true
}
func allowed(p string) bool {
	if !safe(p) {
		return false
	}
	s := strings.ToLower(filepath.Base(p))
	switch s {
	case "makefile", "dockerfile", "license", "readme", "gemfile", "go.mod", "go.sum", "cargo.lock", "yarn.lock", "uv.lock":
		return true
	}
	return strings.Contains(" .py .pyi .ipynb .r .rmd .m .jl .md .txt .rst .html .css .scss .js .jsx .tsx .ts .vue .svelte .c .cc .cpp .cs .java .kt .h .hpp .go .rs .sql .json .yaml .yml .toml .xml .sh .bat .ps1 .lua .rb .php .dart .swift .tex .gradle .csproj .sln .cmake .mod .sum .lock .qmd .tsv .csv .svg ", " "+filepath.Ext(s)+" ") && filepath.Ext(s) != ""
}

var tunnelSecret = regexp.MustCompile("(?im)^[ \\t]*(privatekey|presharedkey)[ \\t]*=")

func content(b []byte) bool {
	return len(b) <= maxFile && utf8.Valid(b) && !bytes.Contains(b, []byte{0}) && !bytes.Contains(b, []byte("PRIVATE KEY-----")) && !tunnelSecret.Match(b)
}
func validate(f Files) error {
	seen := map[string]bool{}
	total := 0
	if len(f) == 0 || len(f) > maxCount {
		return errors.New("没有可共享的文件，或超过 4000 个")
	}
	for p, b := range f {
		key := strings.ToLower(p)
		total += len(b)
		if seen[key] || !allowed(p) || !content(b) || total > maxSize {
			return fmt.Errorf("文件名、大小或内容不合规 %q", p)
		}
		seen[key] = true
	}
	return nil
}
func scan(dir string) (Files, int, error) {
	out := Files{}
	skip := 0
	total := 0
	if err := checkRoot(dir); err != nil {
		return nil, 0, err
	}
	root, e := os.OpenRoot(dir)
	if e != nil {
		return nil, 0, e
	}
	defer root.Close()
	var walk func(string) error
	walk = func(rel string) error {
		d, e := root.Open(rel)
		if e != nil {
			return e
		}
		entries, e := d.ReadDir(-1)
		d.Close()
		if e != nil {
			return e
		}
		for _, a := range entries {
			name := filepath.Join(rel, a.Name())
			p := filepath.ToSlash(name)
			if !safe(p) {
				skip++
				continue
			}
			st, e := root.Lstat(name)
			if e != nil {
				return e
			}
			if badLink(st) {
				skip++
				continue
			}
			if st.IsDir() {
				if e = walk(name); e != nil {
					return e
				}
				continue
			}
			if !st.Mode().IsRegular() || !allowed(p) || st.Size() > maxFile {
				skip++
				continue
			}
			h, e := root.Open(name)
			if e != nil {
				return e
			}
			online, e := h.Stat()
			if e != nil || !online.Mode().IsRegular() || !single(h, online) {
				h.Close()
				skip++
				continue
			}
			b, e := io.ReadAll(io.LimitReader(h, maxFile+1))
			h.Close()
			if e != nil {
				return e
			}
			if !content(b) {
				skip++
				continue
			}
			total += len(b)
			if total > maxSize || len(out) >= maxCount {
				return errors.New("超过 32 MiB 或 4000 个文件，请选择更小的目录")
			}
			out[p] = b
		}
		return nil
	}
	if e = walk("."); e != nil {
		return nil, 0, e
	}
	return out, skip, validate(out)
}
func save(dir string, f Files) error {
	if e := validate(f); e != nil {
		return e
	}
	r, e := os.OpenRoot(dir)
	if e != nil {
		return e
	}
	defer r.Close()
	for _, p := range paths(f) {
		n := filepath.FromSlash(p)
		if e = r.MkdirAll(filepath.Dir(n), 0700); e != nil {
			return e
		}
		h, e := r.OpenFile(n, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		_, e = h.Write(f[p])
		ce := h.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
	}
	return nil
}
func diff(a, b Files) string {
	var w strings.Builder
	for _, p := range paths(b) {
		if old, ok := a[p]; !ok {
			fmt.Fprintln(&w, "+ ", p)
		} else if !bytes.Equal(old, b[p]) {
			fmt.Fprintln(&w, "~ ", p)
		}
	}
	for _, p := range paths(a) {
		if _, ok := b[p]; !ok {
			fmt.Fprintln(&w, "- ", p)
		}
	}
	return w.String()
}
func encode(f Files) []byte { b, _ := json.Marshal(f); return b }
