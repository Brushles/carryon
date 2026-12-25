package epic

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// AddPlayed fills in how long each game was played and when it was last started. Only the new
// launcher keeps this on the computer:
//
//	cache\prod\account\<account>\playtime-cache.json  hours Epic's servers know of, in seconds
//	playtime\journal.json                             sessions not sent to the servers yet
//	last-played.json                                  account -> "namespace:item:app" -> time
//
// The hours come from the account whose cache was written last, which is the one signed in.
func (in Install) AddPlayed(games []Game) {
	if in.Kind != V2 || len(games) == 0 {
		return
	}
	played, account := in.playtimes()
	last := in.lastPlayed(account)
	for i := range games {
		id := strings.ToLower(games[i].ID)
		games[i].Played, games[i].LastPlayed = played[id], last[id]
	}
}

func (in Install) playtimes() (map[string]int64, string) {
	out := map[string]int64{}
	files, _ := filepath.Glob(filepath.Join(in.Data, "cache", "prod", "account", "*", "playtime-cache.json"))
	newest, when := "", time.Time{}
	for _, f := range files {
		if st, err := os.Stat(f); err == nil && (newest == "" || st.ModTime().After(when)) {
			newest, when = f, st.ModTime()
		}
	}
	account := ""
	if b, err := os.ReadFile(newest); err == nil {
		account = filepath.Base(filepath.Dir(newest))
		var c struct {
			Items []struct {
				App   string  `json:"artifactId"`
				Total float64 `json:"totalTime"`
			} `json:"items"`
		}
		if lenient(b, &c) {
			for _, i := range c.Items {
				if i.Total > 0 {
					out[strings.ToLower(i.App)] = int64(i.Total)
				}
			}
		}
	}
	// The journal only stands in for games the cache doesn't have: once a session has been sent it
	// is part of the total, and counting it twice would be worse than missing the latest one.
	var journal map[string]map[string][]struct{ Start, End time.Time }
	if b, err := os.ReadFile(filepath.Join(in.Data, "playtime", "journal.json")); err == nil && lenient(b, &journal) {
		for app, sessions := range ofAccount(journal, account) {
			if app = strings.ToLower(app); out[app] > 0 {
				continue
			}
			var sum time.Duration
			for _, s := range sessions {
				if d := s.End.Sub(s.Start); !s.Start.IsZero() && d > 0 {
					sum += d
				}
			}
			if sum >= time.Second {
				out[app] = int64(sum / time.Second)
			}
		}
	}
	return out, account
}

func (in Install) lastPlayed(account string) map[string]int64 {
	out := map[string]int64{}
	var all map[string]map[string]json.RawMessage
	b, err := os.ReadFile(filepath.Join(in.Data, "last-played.json"))
	if err != nil || !lenient(b, &all) {
		return out
	}
	for key, raw := range ofAccount(all, account) {
		var t time.Time
		if json.Unmarshal(raw, &t) != nil || t.Unix() <= 0 {
			continue
		}
		app := strings.ToLower(key[strings.LastIndexByte(key, ':')+1:])
		out[app] = max(out[app], t.Unix())
	}
	return out
}

// ofAccount picks the entries of one account. When it isn't there and only one other is, that is
// the same person before the launcher filled its cache.
func ofAccount[V any](all map[string]map[string]V, account string) map[string]V {
	if m, ok := all[account]; ok || len(all) != 1 {
		return m
	}
	for _, m := range all {
		return m
	}
	return nil
}
