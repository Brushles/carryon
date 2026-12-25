//go:build windows

package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"carryon/internal/drives"
	"carryon/internal/shell"
)

const title = "CarryOn"

var (
	user32  = windows.NewLazySystemDLL("user32.dll")
	dwmapi  = windows.NewLazySystemDLL("dwmapi.dll")
	shell32 = windows.NewLazySystemDLL("shell32.dll")
	ole32   = windows.NewLazySystemDLL("ole32.dll")

	pSetWindowLongPtr = user32.NewProc("SetWindowLongPtrW")
	pCallWindowProc   = user32.NewProc("CallWindowProcW")
	pSetWindowPos     = user32.NewProc("SetWindowPos")
	pPostMessage      = user32.NewProc("PostMessageW")
	pFindWindow       = user32.NewProc("FindWindowW")
	pShowWindow       = user32.NewProc("ShowWindow")
	pSetForeground    = user32.NewProc("SetForegroundWindow")
	pGetDpiForSystem  = user32.NewProc("GetDpiForSystem")
	pGetSystemMetrics = user32.NewProc("GetSystemMetrics")
	pDwmSetAttribute  = dwmapi.NewProc("DwmSetWindowAttribute")
	pBrowseForFolder  = shell32.NewProc("SHBrowseForFolderW")
	pPathFromIDList   = shell32.NewProc("SHGetPathFromIDListW")
)

const (
	wmClose      = 0x0010
	wmDpiChanged = 0x02E0
	swRestore    = 9
)

var (
	mainWindow uintptr
	oldProc    uintptr
	forceClose bool
)

func run(s *shell.Shell, forceBrowser bool) error {
	_ = os.MkdirAll(dataDir(""), 0o755)
	if leaveStick() {
		return nil
	}
	_ = os.Chdir(dataDir("")) // a working folder on the stick would block ejecting it
	name, _ := windows.UTF16PtrFromString(`Local\CarryOnSingleInstance`)
	if _, err := windows.CreateMutex(nil, false, name); errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		if focusExisting() {
			return nil
		}
		s.Steam.Second, s.Epic.Second = true, true
	}
	// The programs this one replaces may be open and in the middle of an install.
	s.Steam.Second = s.Steam.Second || running(`Local\WalizkaSingleInstance`)
	s.Epic.Second = s.Epic.Second || running(`Local\EpicCarryOnSingleInstance`)
	s.Steam.Pick = func() string { return pickFolder("Steam / SteamLibrary") }
	s.Epic.Pick = func() string { return pickFolder("Epic Games") }
	url, err := s.Listen()
	if err != nil {
		return err
	}
	if !forceBrowser {
		if v, err := webviewloader.GetInstalledVersion(); err == nil && v != "" {
			if window(s, url) {
				return nil
			}
		}
	}
	return browse(s, url)
}

// running reports whether a program that holds the given mutex is open.
func running(mutex string) bool {
	name, _ := windows.UTF16PtrFromString(mutex)
	h, err := windows.OpenMutex(windows.SYNCHRONIZE, false, name)
	if err != nil {
		return false
	}
	windows.CloseHandle(h)
	return true
}

// leaveStick handles a start from a USB drive. That drive may have to be swapped for the next one
// in the middle of an install, and Windows kills programs whose file disappears. So the program
// copies itself to the local profile and carries on from there.
func leaveStick() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	vol := strings.ToUpper(filepath.VolumeName(exe)) + `\`
	if !slices.ContainsFunc(drives.List(), func(d drives.Drive) bool { return d.External && d.Path == vol }) {
		return false
	}
	to := dataDir("CarryOn.exe")
	b, err := os.ReadFile(exe)
	if err != nil {
		return false
	}
	if old, err := os.ReadFile(to); err != nil || !bytes.Equal(old, b) {
		if os.WriteFile(to+".new", b, 0o755) != nil {
			return false
		}
		if os.Rename(to+".new", to) != nil { // an older copy is running: it takes over below
			_ = os.Remove(to + ".new")
		}
	}
	c := exec.Command(to, os.Args[1:]...)
	c.Dir = dataDir("")
	return c.Start() == nil
}

func focusExisting() bool {
	class, _ := windows.UTF16PtrFromString("webview")
	text, _ := windows.UTF16PtrFromString(title)
	h, _, _ := pFindWindow.Call(uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(text)))
	if h == 0 {
		return false
	}
	pShowWindow.Call(h, swRestore)
	pSetForeground.Call(h)
	return true
}

func dataDir(sub string) string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "CarryOn", sub)
}

func scale(v int) int {
	if pGetDpiForSystem.Find() != nil {
		return v
	}
	dpi, _, _ := pGetDpiForSystem.Call()
	return v * int(dpi) / 96
}

// window shows the interface in a WebView2 window. It returns false when that isn't possible.
func window(s *shell.Shell, url string) bool {
	os.Setenv("WEBVIEW2_DEFAULT_BACKGROUND_COLOR", "FF171D25") // no white flash
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		AutoFocus: true,
		DataPath:  dataDir("webview"),
		WindowOptions: webview2.WindowOptions{
			Title:  title,
			Width:  uint(min(scale(1240), int(sw))),
			Height: uint(min(scale(800), int(sh)*94/100)),
			IconId: 1,
			Center: true,
		},
	})
	if w == nil {
		return false
	}
	mainWindow = uintptr(w.Window())
	paint("steam")
	w.SetSize(min(scale(940), int(sw)), min(scale(600), int(sh)), webview2.HintMin)

	oldProc, _, _ = pSetWindowLongPtr.Call(mainWindow, ^uintptr(3) /* GWLP_WNDPROC */, windows.NewCallback(
		func(h, msg, wp, lp uintptr) uintptr {
			switch msg {
			case wmClose:
				if !forceClose && s.Busy() {
					w.Eval("window.askQuit && window.askQuit()")
					return 0
				}
			case wmDpiChanged:
				r := (*windows.Rect)(*(*unsafe.Pointer)(unsafe.Pointer(&lp)))
				pSetWindowPos.Call(h, 0, uintptr(r.Left), uintptr(r.Top),
					uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), 0x0014 /* NOZORDER|NOACTIVATE */)
				return 0
			}
			r, _, _ := pCallWindowProc.Call(oldProc, h, msg, wp, lp)
			return r
		}))
	_ = w.Bind("nativeQuit", func() {
		forceClose = true
		pPostMessage.Call(mainWindow, wmClose, 0, 0)
	})
	_ = w.Bind("nativeTheme", paint)
	w.Navigate(url)
	w.Run()
	return true
}

// paint gives the title bar the colour of the open half of the interface.
func paint(store string) {
	dark, caption, text := uint32(1), uint32(0x00251D17), uint32(0x00A0988F) // COLORREF is 0x00BBGGRR
	if store == "epic" {
		caption, text = 0x001C1818, 0x00AEACAC
	}
	dwm(20, &dark)
	dwm(35, &caption)
	dwm(36, &text)
	dwm(34, &caption)
}

func dwm(attr uintptr, v *uint32) {
	if pDwmSetAttribute.Find() == nil {
		pDwmSetAttribute.Call(mainWindow, attr, uintptr(unsafe.Pointer(v)), 4)
	}
}

// browse is the fallback for computers without the WebView2 runtime.
func browse(s *shell.Shell, url string) error {
	started := false
	if edge := edgePath(); edge != "" {
		started = exec.Command(edge, "--app="+url, "--user-data-dir="+dataDir("edge"),
			"--no-first-run", "--window-size=1240,800").Start() == nil
	}
	if !started {
		if err := exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start(); err != nil {
			return err
		}
	}
	for s.Idle() < 25*time.Second {
		time.Sleep(time.Second)
	}
	return nil
}

func edgePath() string {
	for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		k, err := registry.OpenKey(root, `SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\msedge.exe`, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		p, _, err := k.GetStringValue("")
		k.Close()
		p = strings.Trim(p, `"`)
		if err == nil {
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	return ""
}

type browseInfo struct {
	owner, root        uintptr
	displayName, title *uint16
	flags              uint32
	callback, param    uintptr
	image              int32
}

// pickFolder shows the system folder dialog and returns "" when it was cancelled.
func pickFolder(title string) string {
	out := make(chan string, 1)
	go func() {
		runtime.LockOSThread() // a dialog needs its own single-threaded apartment
		_ = windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED)
		defer windows.CoUninitialize()
		var name, path [windows.MAX_PATH]uint16
		t, _ := windows.UTF16PtrFromString(title)
		bi := browseInfo{owner: mainWindow, displayName: &name[0], title: t, flags: 0x1 | 0x40 | 0x200}
		id, _, _ := pBrowseForFolder.Call(uintptr(unsafe.Pointer(&bi)))
		if id == 0 {
			out <- ""
			return
		}
		pPathFromIDList.Call(id, uintptr(unsafe.Pointer(&path[0])))
		ole32.NewProc("CoTaskMemFree").Call(id)
		out <- windows.UTF16ToString(path[:])
	}()
	return <-out
}

func showError(err error) {
	t, _ := windows.UTF16PtrFromString(title)
	m, _ := windows.UTF16PtrFromString(err.Error())
	_, _ = windows.MessageBox(0, m, t, windows.MB_ICONERROR)
}
