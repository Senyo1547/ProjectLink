package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func badLink(i os.FileInfo) bool {
	x, ok := i.Sys().(*syscall.Win32FileAttributeData)
	return !ok || x.FileAttributes&0x400 != 0 || i.Mode()&os.ModeSymlink != 0
}
func single(h *os.File, i os.FileInfo) bool {
	var info syscall.ByHandleFileInformation
	return syscall.GetFileInformationByHandle(syscall.Handle(h.Fd()), &info) == nil && info.NumberOfLinks == 1 && info.FileAttributes&0x400 == 0
}
func checkRoot(dir string) error {
	if !filepath.IsAbs(dir) || strings.HasPrefix(dir, "\\") || filepath.Dir(dir) == dir {
		return errors.New("请使用本机磁盘上的项目子目录")
	}
	for p := dir; filepath.Dir(p) != p; p = filepath.Dir(p) {
		i, e := os.Lstat(p)
		if e != nil {
			return e
		}
		if badLink(i) {
			return errors.New("请选普通目录，避免链接、联接或云盘占位符")
		}
	}
	return nil
}
