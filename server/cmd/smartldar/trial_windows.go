package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32              = windows.NewLazySystemDLL("kernel32.dll")
	getConsoleProcessList = kernel32.NewProc("GetConsoleProcessList")
)

// detach gives the database programs a hidden console of their own, so that Ctrl+C or closing
// the trial's window reaches only this program, which then stops the database in order.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW | windows.CREATE_NEW_PROCESS_GROUP}
}

// endTogether puts the database server into a job that Windows ends with this program. After a
// closed window there are only about 5 seconds for an orderly stop; without the job a server
// that needs longer would stay behind unseen. The database recovers by itself on the next start.
func endTogether(pid int) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE}}
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		_ = windows.CloseHandle(job)
		return
	}
	h, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		_ = windows.CloseHandle(job)
		return
	}
	defer windows.CloseHandle(h)
	_ = windows.AssignProcessToJobObject(job, h)
	// The job handle stays open on purpose: Windows closes it when this program ends.
}

// lockFile takes a file for this program alone; free is false while another one holds it.
func lockFile(path string) (f *os.File, free bool, err error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, false, err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_ALWAYS, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return os.NewFile(uintptr(h), path), true, nil
}

// grantFolder gives the user's own account access to the folder. Started as administrator, the
// database gives up the administrator rights and could otherwise not enter a folder that belongs
// to the administrators.
func grantFolder(dir string) {
	u, err := user.Current()
	if err != nil {
		return // only a precaution
	}
	cmd := exec.Command("icacls", dir, "/grant", "*"+u.Uid+":(OI)(CI)F", "/Q")
	detach(cmd)
	_ = cmd.Run()
}

// pgPath returns a plain ASCII form of a folder's path. The database programs read paths in the
// system's code page and fail on others: initdb on a Chinese Windows already stops at a folder
// with a Chinese name. The short form (8.3) of a path is ASCII; on disks without short names a
// junction in ProgramData leads to the folder until the trial ends.
func pgPath(p string) (string, func(), error) {
	if isASCII(p) {
		return p, func() {}, nil
	}
	if w, err := windows.UTF16PtrFromString(p); err == nil {
		buf := make([]uint16, 1024)
		if n, err := windows.GetShortPathName(w, &buf[0], uint32(len(buf))); err == nil && n > 0 && int(n) < len(buf) {
			if s := windows.UTF16ToString(buf); isASCII(s) {
				return s, func() {}, nil
			}
		}
	}
	base := filepath.Join(os.Getenv("ProgramData"), "SmartLDAR-trial")
	sum := sha256.Sum256([]byte(p))
	link := filepath.Join(base, hex.EncodeToString(sum[:6]))
	if isASCII(base) && filepath.IsAbs(base) && os.MkdirAll(base, 0o755) == nil {
		// Junctions left by killed programs: this one and those whose folder is gone. Removing a
		// junction does not touch what it leads to.
		_ = os.Remove(link)
		if old, err := os.ReadDir(base); err == nil {
			for _, e := range old {
				if _, err := os.Stat(filepath.Join(base, e.Name())); errors.Is(err, os.ErrNotExist) {
					_ = os.Remove(filepath.Join(base, e.Name()))
				}
			}
		}
		cmd := exec.Command("cmd")
		detach(cmd)
		cmd.SysProcAttr.CmdLine = fmt.Sprintf(`cmd /d /c mklink /J "%s" "%s"`, link, p)
		if err := cmd.Run(); err == nil {
			if _, err := os.Stat(link); err == nil {
				return link, func() { _ = os.Remove(link); _ = os.Remove(base) }, nil
			}
		}
	}
	return "", nil, fmt.Errorf("数据库程序不支持这个路径，请把文件夹移到只有英文字母和数字的位置（如 C:\\SmartLDAR）再运行：%s", p)
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// holdWindow keeps the message readable when the program was started by a double click: the
// window would close with the program.
func holdWindow() {
	var pids [2]uint32
	if n, _, _ := getConsoleProcessList.Call(uintptr(unsafe.Pointer(&pids[0])), 2); n != 1 {
		return // started from a command line or a script
	}
	fmt.Print("\n按回车键关闭窗口")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}
