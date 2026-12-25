package steam

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAddPlayed(t *testing.T) {
	root := t.TempDir()
	write := func(account, apps string, age time.Duration) {
		p := filepath.Join(root, "userdata", account, "config", "localconfig.vdf")
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		text := `"UserLocalConfigStore" { "note" "a \"quoted\" value" "Software" { "Valve" { "Steam" { "Apps" { ` + apps + ` } } } } }`
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		_ = os.Chtimes(p, time.Now(), time.Now().Add(-age))
	}
	write("1", `"10" { "LastPlayed" "1700000000" "Playtime" "999" }`, time.Hour)
	write("2", `"10" { "LastPlayed" "1797000000" "Playtime" "90" } "20" { "cloud" { } "LastPlayed" "0" }`, 0)
	gs := []Game{{AppID: "10"}, {AppID: "20"}, {AppID: "30"}}
	AddPlayed(Install{Root: root}, gs)
	if gs[0].Played != 5400 || gs[0].LastPlayed != 1797000000 {
		t.Errorf("game of the signed-in account: %+v", gs[0])
	}
	for _, g := range gs[1:] {
		if g.Played != 0 || g.LastPlayed != 0 {
			t.Errorf("never played: %+v", g)
		}
	}
	AddPlayed(Install{Root: t.TempDir()}, gs[1:])
	AddPlayed(Install{}, gs[1:])
}
