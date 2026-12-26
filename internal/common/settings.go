// Package common holds what the Steam half and the Epic half of the program share.
package common

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type Settings struct {
	Steam      string `json:"steam"`      // Steam or library folder given by hand
	EpicFolder string `json:"epicFolder"` // folder for Epic games given by hand
	Lang       string `json:"lang"`
	SteamSort  string `json:"steamSort"` // order of the games: name, size, last or time
	EpicSort   string `json:"epicSort"`
	Bytes      bool   `json:"bytes"` // show speeds in bytes instead of bits
	Compress   bool   `json:"compress"`
	WithApp    bool   `json:"withApp"`
	Verify     bool   `json:"verify"`
	Restart    bool   `json:"restart"`
	Delete     bool   `json:"delete"` // for the next installation only
}

// Store keeps the settings in memory and on disk.
type Store struct {
	mu   sync.Mutex
	s    Settings
	file string
}

// Load reads the settings. Those of the programs this one replaces (Walizka, and Epic Carry On,
// which was separate before 2.0) are taken over the first time.
func Load() *Store {
	st := &Store{s: Settings{Compress: true, WithApp: true, Verify: true, Restart: true}}
	dir, err := os.UserConfigDir()
	if err != nil {
		return st
	}
	read := func(name string, v any) bool {
		b, err := os.ReadFile(filepath.Join(dir, name, "settings.json"))
		return err == nil && json.Unmarshal(b, v) == nil
	}
	st.file = filepath.Join(dir, "CarryOn", "settings.json")
	var known map[string]json.RawMessage
	_ = read("CarryOn", &known)
	if _, merged := known["epicFolder"]; !merged {
		var old struct {
			Folder string `json:"folder"`
		}
		_ = read("EpicCarryOn", &old)
		_ = read("EpicCarryOn", &st.s)
		_ = read("Walizka", &st.s)
		st.s.EpicFolder = old.Folder
	}
	_ = read("CarryOn", &st.s)
	st.s.Delete = false // never carried over: a choice made once must not delete a package later
	return st
}

func (st *Store) Get() Settings {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.s
}

// Patch changes only the settings named in a JSON object, so the two halves of the interface can't
// overwrite each other's choices with stale ones.
func (st *Store) Patch(change []byte) error {
	st.mu.Lock()
	defer st.mu.Unlock()
	s := st.s
	if err := json.Unmarshal(change, &s); err != nil {
		return err
	}
	st.s = s
	if st.file == "" {
		return nil
	}
	_ = os.MkdirAll(filepath.Dir(st.file), 0o755)
	if b, err := json.MarshalIndent(s, "", "  "); err == nil {
		_ = os.WriteFile(st.file, b, 0o644)
	}
	return nil
}
