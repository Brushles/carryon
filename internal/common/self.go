package common

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// CopySelf puts the program into the CarryOn folder of a drive, so the other computer can start it
// from there. Packages of both stores use this one copy.
func CopySelf(root string) {
	if runtime.GOOS != "windows" {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	src, err := os.Open(exe)
	if err != nil {
		return
	}
	defer src.Close()
	to := filepath.Join(root, "CarryOn", "CarryOn.exe")
	if a, err := os.Stat(to); err == nil {
		if b, err := src.Stat(); err == nil && os.SameFile(a, b) {
			return
		}
	}
	if os.MkdirAll(filepath.Dir(to), 0o755) != nil {
		return
	}
	dst, err := os.Create(to)
	if err != nil {
		return
	}
	_, err = io.Copy(dst, src)
	if e := dst.Sync(); err == nil {
		err = e
	}
	if e := dst.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(to)
	}
}

// RemoveSelf takes the program off a drive together with the folders it made there, so that
// nothing is left. It does nothing while the drive still holds games of either store, and it never
// touches files that the program didn't put there.
func RemoveSelf(root string) error {
	folders := []string{"CarryOn", "EpicCarryOn", "Walizka"} // the last two: names from before 2.0
	for _, f := range folders {
		es, _ := os.ReadDir(filepath.Join(root, f))
		for _, e := range es {
			if e.IsDir() {
				return nil
			}
		}
	}
	var first error
	for _, f := range folders {
		dir := filepath.Join(root, f)
		es, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range es {
			if strings.EqualFold(e.Name(), f+".exe") {
				if err := os.Remove(filepath.Join(dir, e.Name())); err != nil && !errors.Is(err, os.ErrNotExist) && first == nil {
					first = err
				}
			}
		}
		_ = os.Remove(dir) // only succeeds when empty
	}
	return first
}
