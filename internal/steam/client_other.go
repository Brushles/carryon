//go:build !windows

package steam

import (
	"os"
	"path/filepath"
)

// The client can only be controlled on Windows. On other systems these functions work on a
// folder given in CARRYON_STEAM, which is how the tests and the UI preview run.

func Find() Install { return At(os.Getenv("CARRYON_STEAM")) }

func At(dir string) Install {
	if dir == "" || !isDir(dir) {
		return Install{}
	}
	return Install{Root: dir, Exe: filepath.Join(dir, "steam.exe")}
}

func mark(in Install) string { return filepath.Join(in.Root, ".running") }

func Running() bool             { return isFile(mark(Find())) }
func GameRunning() bool         { return isFile(filepath.Join(Find().Root, ".ingame")) }
func Shutdown(in Install) error { return os.Remove(mark(in)) }
func Start(in Install) error    { return os.WriteFile(mark(in), nil, 0o644) }
