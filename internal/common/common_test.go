package common

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, dir, name, text string) {
	t.Helper()
	p := filepath.Join(dir, name, "settings.json")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func config(t *testing.T) string {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("AppData", os.Getenv("XDG_CONFIG_HOME"))
	return os.Getenv("XDG_CONFIG_HOME")
}

func TestTakesOverOldSettings(t *testing.T) {
	d := config(t)
	write(t, d, "CarryOn", `{"steam":"D:\\Steam","lang":"en","bytes":true,"compress":false}`)
	write(t, d, "EpicCarryOn", `{"folder":"E:\\Epic","lang":"pl","verify":false}`)
	st := Load()
	s := st.Get()
	if s.Steam != `D:\Steam` || s.EpicFolder != `E:\Epic` || s.Lang != "en" || !s.Bytes || s.Compress {
		t.Fatalf("%+v", s)
	}
	// From now on the old program's file no longer counts, even after the folder is cleared.
	if err := st.Patch([]byte(`{"epicFolder":""}`)); err != nil {
		t.Fatal(err)
	}
	if s := Load().Get(); s.EpicFolder != "" || s.Steam != `D:\Steam` {
		t.Fatalf("%+v", s)
	}
}

func TestDefaultsAndPatch(t *testing.T) {
	config(t)
	st := Load()
	if s := st.Get(); !s.Compress || !s.WithApp || !s.Verify || !s.Restart || s.Delete || s.Bytes {
		t.Fatalf("%+v", s)
	}
	_ = st.Patch([]byte(`{"steam":"A"}`))
	_ = st.Patch([]byte(`{"epicFolder":"B"}`))
	if s := Load().Get(); s.Steam != "A" || s.EpicFolder != "B" || !s.Verify {
		t.Fatalf("%+v", s)
	}
}

func TestDeleteIsNotRemembered(t *testing.T) {
	d := config(t)
	write(t, d, "CarryOn", `{"epicFolder":"","delete":true,"bytes":true}`)
	st := Load()
	if s := st.Get(); s.Delete || !s.Bytes {
		t.Fatalf("%+v", s)
	}
	_ = st.Patch([]byte(`{"delete":true}`))
	if !st.Get().Delete || Load().Get().Delete {
		t.Fatal("deleting must be on until the program closes, and off after that")
	}
}

func TestGate(t *testing.T) {
	var g Gate
	if !g.Enter() || g.Enter() {
		t.Fatal("the gate must let exactly one in")
	}
	g.Leave()
	if !g.Enter() {
		t.Fatal("the gate stayed closed")
	}
}

func TestRemoveSelf(t *testing.T) {
	d := t.TempDir()
	put := func(p string) {
		p = filepath.Join(d, filepath.FromSlash(p))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	has := func(p string) bool { _, err := os.Stat(filepath.Join(d, filepath.FromSlash(p))); return err == nil }
	put("CarryOn/CarryOn.exe")
	put("EpicCarryOn/EpicCarryOn.exe")
	put("EpicCarryOn/app1-0123456789ab/info.json")
	put("photos/me.jpg")
	if err := RemoveSelf(d); err != nil || !has("CarryOn/CarryOn.exe") {
		t.Fatal("the program must stay while the other store has a game there", err)
	}
	_ = os.RemoveAll(filepath.Join(d, "EpicCarryOn", "app1-0123456789ab"))
	if err := RemoveSelf(d); err != nil || has("CarryOn") || has("EpicCarryOn") || !has("photos/me.jpg") {
		t.Fatal("something is left, or too much is gone", err)
	}
	put("CarryOn/CarryOn.exe")
	put("CarryOn/notes.txt")
	if err := RemoveSelf(d); err != nil || has("CarryOn/CarryOn.exe") || !has("CarryOn/notes.txt") {
		t.Fatal("only the program may go", err)
	}
}
