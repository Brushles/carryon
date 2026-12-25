package epic

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAddPlayed(t *testing.T) {
	data := t.TempDir()
	write := func(name, text string, age time.Duration) {
		p := filepath.Join(data, filepath.FromSlash(name))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		_ = os.Chtimes(p, time.Now(), time.Now().Add(-age))
	}
	in := Install{Kind: V2, Data: data}
	games := func() []Game { gs := []Game{{ID: "Fortnite"}, {ID: "app2"}, {ID: "app3"}}; in.AddPlayed(gs); return gs }

	for _, g := range games() { // nothing there yet
		if g.Played != 0 || g.LastPlayed != 0 {
			t.Errorf("no files: %+v", g)
		}
	}
	const at = "2026-12-20T18:30:00.123Z"
	want, _ := time.Parse(time.RFC3339, at)
	write("cache/prod/account/old/playtime-cache.json", `{"items":[{"artifactId":"Fortnite","totalTime":7}]}`, time.Hour)
	write("cache/prod/account/me/playtime-cache.json", `{"schemaVersion":1,"items":[{"artifactId":"fortnite","totalTime":2359430}]}`, 0)
	write("playtime/journal.json", `{"me":{"Fortnite":[{"start":"2026-12-20T18:00:00Z","end":"2026-12-20T18:30:00Z"}],"app2":[{"start":"2026-12-20T18:00:00Z","end":"2026-12-20T18:10:00Z"},{"start":"2026-12-21T18:00:00Z"}]}}`, 0)
	write("last-played.json", `{"old":{"ns:i:app3":"`+at+`"},"me":{"ns:i:Fortnite":"`+at+`","ns:i:app2":5}}`, 0)
	gs := games()
	if gs[0].Played != 2359430 || gs[0].LastPlayed != want.Unix() {
		t.Errorf("Fortnite: %+v", gs[0])
	}
	if gs[1].Played != 600 || gs[1].LastPlayed != 0 {
		t.Errorf("only in the journal: %+v", gs[1])
	}
	if gs[2].LastPlayed != 0 {
		t.Errorf("another account's game: %+v", gs[2])
	}
	write("last-played.json", `not json`, 0)
	write("cache/prod/account/me/playtime-cache.json", `[]`, 0)
	games()
}
