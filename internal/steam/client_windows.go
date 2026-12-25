//go:build windows

package steam

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func regString(root registry.Key, path, name string) string {
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	s, _, err := k.GetStringValue(name)
	if err != nil {
		return ""
	}
	return s
}

// Find locates the Steam client.
func Find() Install {
	for _, p := range []string{
		regString(registry.CURRENT_USER, `Software\Valve\Steam`, "SteamPath"),
		regString(registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Valve\Steam`, "InstallPath"),
		regString(registry.LOCAL_MACHINE, `SOFTWARE\Valve\Steam`, "InstallPath"),
		`C:\Program Files (x86)\Steam`,
		`C:\Program Files\Steam`,
	} {
		if in := At(p); in.Root != "" {
			return in
		}
	}
	return Install{}
}

// At returns the install when dir contains steam.exe.
func At(dir string) Install {
	if dir == "" {
		return Install{}
	}
	dir = filepath.Clean(filepath.FromSlash(dir))
	exe := filepath.Join(dir, "steam.exe")
	if !isFile(exe) {
		return Install{}
	}
	dir = trueCase(dir)
	return Install{Root: dir, Exe: filepath.Join(dir, "steam.exe")}
}

// trueCase restores the spelling used on disk: Steam keeps its path in the registry in lower case.
func trueCase(p string) string {
	vol := filepath.VolumeName(p)
	out := strings.ToUpper(vol) + `\`
	for _, seg := range strings.Split(strings.Trim(p[len(vol):], `\`), `\`) {
		es, _ := os.ReadDir(out)
		for _, e := range es {
			if strings.EqualFold(e.Name(), seg) {
				seg = e.Name()
				break
			}
		}
		out = filepath.Join(out, seg)
	}
	return out
}

// Running reports whether the Steam client process is alive.
func Running() bool {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(snap)
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		if strings.EqualFold(windows.UTF16ToString(e.ExeFile[:]), "steam.exe") {
			return true
		}
	}
	return false
}

// GameRunning reports whether Steam says a game is being played.
func GameRunning() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Valve\Steam`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue("RunningAppID")
	return err == nil && v != 0
}

func start(exe string, args ...string) error {
	c := exec.Command(exe, args...)
	c.Dir = filepath.Dir(exe)
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP | windows.DETACHED_PROCESS}
	if err := c.Start(); err != nil {
		return err
	}
	return c.Process.Release()
}

// Shutdown asks the client to exit. It returns at once; poll Running.
func Shutdown(in Install) error { return start(in.Exe, "-shutdown") }

// Start launches the client.
func Start(in Install) error { return start(in.Exe) }
