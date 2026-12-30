//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// The program is its own installer: "TokenCat.exe --install" puts it in the person's own programs folder, in the Start menu and in the
// list of installed apps, and starts it; "--uninstall" takes that away again. Both ask nothing, as winget wants it, and need no
// administrator. Settings stay when it is removed.

const appsKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\TokenCat`

func installedExe() string {
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "TokenCat", programFile)
}

func startMenuLink() string {
	d, _ := os.UserConfigDir()
	return filepath.Join(d, "Microsoft", "Windows", "Start Menu", "Programs", "TokenCat.lnk")
}

func samePath(a, b string) bool { return strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) }

/* ---------- its entry in the list of installed apps ---------- */

func setAppsEntry(values map[string]any) error {
	var key uintptr
	if r := call(advapi32, "RegCreateKeyExW", 0x80000001, wide(appsKey), 0, 0, 0, 0x20006, 0, uintptr(unsafe.Pointer(&key)), 0); r != 0 || key == 0 {
		return fmt.Errorf("설치된 앱 등록 실패 %d", r)
	}
	defer call(advapi32, "RegCloseKey", key)
	for name, v := range values {
		switch x := v.(type) {
		case string:
			w, err := syscall.UTF16FromString(x)
			if err != nil {
				return err
			}
			call(advapi32, "RegSetValueExW", key, wide(name), 0, 1, uintptr(unsafe.Pointer(&w[0])), uintptr(len(w)*2))
		case int:
			n := uint32(x)
			call(advapi32, "RegSetValueExW", key, wide(name), 0, 4, uintptr(unsafe.Pointer(&n)), 4)
		}
	}
	return nil
}

func hasAppsEntry() bool {
	var n uint32
	return call(advapi32, "RegGetValueW", 0x80000001, wide(appsKey), wide("UninstallString"), 2, 0, 0, uintptr(unsafe.Pointer(&n))) == 0
}

// noteInstalled keeps the version in the list of installed apps right after the program has changed its own.
func noteInstalled() {
	if self, err := os.Executable(); err == nil && samePath(self, installedExe()) && hasAppsEntry() {
		setAppsEntry(map[string]any{"DisplayVersion": version})
	}
}

/* ---------- its place in the Start menu ---------- */

var (
	clsidLink = guid{0x00021401, 0, 0, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidLink   = guid{0x000214F9, 0, 0, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidFile   = guid{0x0000010B, 0, 0, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
)

func makeLink(at, target string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	call(ole32, "CoInitializeEx", 0, 2)
	defer call(ole32, "CoUninitialize")
	var link, file *com
	if call(ole32, "CoCreateInstance", uintptr(unsafe.Pointer(&clsidLink)), 0, 1, uintptr(unsafe.Pointer(&iidLink)), uintptr(unsafe.Pointer(&link))) != 0 || link == nil {
		return errors.New("시작 메뉴 등록 실패")
	}
	defer link.free()
	link.call(20, wide(target))              // SetPath
	link.call(9, wide(filepath.Dir(target))) // SetWorkingDirectory
	link.call(7, wide("TokenCat"))           // SetDescription
	if link.call(0, uintptr(unsafe.Pointer(&iidFile)), uintptr(unsafe.Pointer(&file))) != 0 || file == nil {
		return errors.New("시작 메뉴 등록 실패")
	}
	defer file.free()
	os.MkdirAll(filepath.Dir(at), 0o700)
	if r := file.call(6, wide(at), 1); r != 0 { // Save
		return fmt.Errorf("시작 메뉴 등록 실패 %x", r)
	}
	return nil
}

/* ---------- there and away again ---------- */

// setupLock lets only one installation, removal or change of version go on at a time, whoever started them.
func setupLock(wait time.Duration) (done func(), ok bool) {
	runtime.LockOSThread() // the lock belongs to the thread that took it
	h := call(kernel32, "CreateMutexW", 0, 0, wide("TokenCat.setup"))
	if h == 0 {
		runtime.UnlockOSThread()
		return func() {}, true
	}
	if r := call(kernel32, "WaitForSingleObject", h, uintptr(wait.Milliseconds())); r != 0 && r != 0x80 { // 0x80: whoever had it is gone
		call(kernel32, "CloseHandle", h)
		runtime.UnlockOSThread()
		return nil, false
	}
	return func() {
		call(kernel32, "ReleaseMutex", h)
		call(kernel32, "CloseHandle", h)
		runtime.UnlockOSThread()
	}, true
}

// patiently tries again for a few seconds: a virus scanner likes to hold a new file for a moment.
func patiently(what func() error) (err error) {
	for i := 0; i < 24; i++ {
		if err = what(); err == nil {
			return nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	return
}

func install() error {
	done, ok := setupLock(time.Minute)
	if !ok {
		return errors.New("다른 설치가 진행 중")
	}
	defer done()
	self, err := os.Executable()
	if err != nil {
		return err
	}
	to := installedExe()
	dir := filepath.Dir(to)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if !samePath(self, to) {
		closeRunning("TokenCat")
		fresh, old := to+".new", ""
		if err := patiently(func() error { return copyFile(self, fresh) }); err != nil {
			os.Remove(fresh)
			return err
		}
		if isFile(to) { // a file in use can be moved aside, not overwritten
			old = to + ".old"
			if os.Remove(old); isFile(old) {
				old = fmt.Sprintf("%s.%d.old", to, time.Now().UnixNano())
			}
			if err := patiently(func() error { return os.Rename(to, old) }); err != nil {
				os.Remove(fresh)
				return err
			}
		}
		if err := patiently(func() error { return os.Rename(fresh, to) }); err != nil {
			if old != "" { // better the one before than none
				os.Rename(old, to)
			}
			return err
		}
		if old != "" {
			os.Remove(old)
		}
	}
	again := hasAppsEntry()
	size := 0
	if st, err := os.Stat(to); err == nil {
		size = int(st.Size() / 1024)
	}
	if err := setAppsEntry(map[string]any{"DisplayName": "TokenCat", "DisplayVersion": version, "Publisher": "grkygrt1476", "DisplayIcon": to, "InstallLocation": dir,
		"UninstallString": `"` + to + `" --uninstall`, "QuietUninstallString": `"` + to + `" --uninstall`, "URLInfoAbout": "https://github.com/" + repo,
		"NoModify": 1, "NoRepair": 1, "EstimatedSize": size}); err != nil {
		return err
	}
	if err := makeLink(startMenuLink(), to); err != nil {
		logLine("설치: " + err.Error()) // it works without
	}
	if !again || startsWithWindows() != "" { // on from the first installation; whoever turned it off since keeps it off
		setStart(`"` + to + `"`)
	}
	logLine("설치 " + version)
	// opened by Explorer, it runs as the person themselves even when the installation was started by an administrator
	return exec.Command("explorer.exe", to).Start()
}

// fromBrowser says that a file came down with a browser: Windows marks those, and the folder for downloads holds the others.
func fromBrowser(path string) bool {
	if f, err := os.Open(path + ":Zone.Identifier"); err == nil {
		f.Close()
		return true
	}
	return samePath(filepath.Dir(path), home("Downloads"))
}

// settle is a double click on the downloaded file: it installs itself and says true, for the installed one goes on from there. When
// this version or a later one is installed already, that one is opened.
func settle() bool {
	self, err := os.Executable()
	if err != nil || fromStore() || samePath(self, installedExe()) || !fromBrowser(self) {
		return false
	}
	if isFile(installedExe()) && hasAppsEntry() && !newer(version, installedVersion()) {
		return exec.Command("explorer.exe", installedExe()).Start() == nil
	}
	if err := install(); err != nil { // it runs from where it is, as before
		logLine("더블클릭 설치: " + err.Error())
		return false
	}
	return true
}

func installedVersion() string {
	var b [40]uint16
	n := uint32(len(b) * 2)
	if call(advapi32, "RegGetValueW", 0x80000001, wide(appsKey), wide("DisplayVersion"), 2, 0, uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&n))) != 0 {
		return ""
	}
	return syscall.UTF16ToString(b[:])
}

func uninstall() error {
	done, ok := setupLock(time.Minute)
	if !ok {
		return errors.New("다른 설치가 진행 중")
	}
	defer done()
	closeRunning("TokenCat")
	to := installedExe()
	if strings.Contains(strings.ToLower(startsWithWindows()), strings.ToLower(to)) {
		setStart("")
	}
	os.Remove(startMenuLink())
	os.RemoveAll(filepath.Join(dataDir(), "versions"))
	dir := filepath.Dir(to)
	if self, err := os.Executable(); err == nil && samePath(self, to) {
		// a running program cannot delete its own file, but it can move it to the temporary folder, which Windows clears
		if err := os.Rename(to, filepath.Join(os.TempDir(), fmt.Sprintf("TokenCat-%d.old", time.Now().UnixNano()))); err != nil {
			logLine("삭제: " + err.Error())
		}
	}
	err := patiently(func() error { return os.RemoveAll(dir) }) // the copy that watched the taskbar may take a moment to end
	call(advapi32, "RegDeleteTreeW", 0x80000001, wide(appsKey))
	logLine(fmt.Sprintf("삭제 %v", err))
	return err
}
