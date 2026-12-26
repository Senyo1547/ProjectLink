package main

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

func badLink(i os.FileInfo) bool            { return i.Mode()&os.ModeSymlink != 0 }
func single(h *os.File, i os.FileInfo) bool { return i.Sys().(*syscall.Stat_t).Nlink == 1 }
func checkRoot(dir string) error {
	i, e := os.Lstat(dir)
	if e != nil {
		return e
	}
	if badLink(i) {
		return errors.New("link")
	}
	return nil
}
func hidden(c *exec.Cmd) *exec.Cmd { return c }
