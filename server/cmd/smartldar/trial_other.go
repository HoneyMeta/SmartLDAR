//go:build !windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// detach puts the database programs into a process group of their own, so that Ctrl+C reaches
// only this program, which then stops the database in order.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// lockFile takes a file for this program alone; free is false while another one holds it.
func lockFile(path string) (f *os.File, free bool, err error) {
	f, err = os.OpenFile(path, os.O_CREATE|os.O_RDWR|syscall.O_CLOEXEC, 0o600)
	if err != nil {
		return nil, false, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return f, true, nil
}

// Needed on Windows only.
func endTogether(int)                         {}
func grantFolder(string)                      {}
func pgPath(p string) (string, func(), error) { return p, func() {}, nil }
func holdWindow()                             {}
