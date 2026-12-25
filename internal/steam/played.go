package steam

import (
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// AddPlayed fills in how long each game was played and when it was last started. Steam keeps both
// for every account in userdata\<account>\config\localconfig.vdf. The file written last belongs to
// the account that is signed in, so on a shared computer nobody sees someone else's hours.
func AddPlayed(in Install, games []Game) {
	apps := playedApps(in)
	for i := range games {
		a := apps.Get(games[i].AppID)
		if n := number(a, "Playtime"); n > 0 { // minutes
			games[i].Played = n * 60
		}
		if n := number(a, "LastPlayed"); n > 0 {
			games[i].LastPlayed = n
		}
	}
}

func number(n *Node, key string) int64 {
	v, _ := strconv.ParseInt(n.Str(key), 10, 64)
	return v
}

func playedApps(in Install) *Node {
	if in.Root == "" {
		return nil
	}
	files, _ := filepath.Glob(filepath.Join(in.Root, "userdata", "*", "config", "localconfig.vdf"))
	newest, when := "", time.Time{}
	for _, f := range files {
		if st, err := os.Stat(f); err == nil && (newest == "" || st.ModTime().After(when)) {
			newest, when = f, st.ModTime()
		}
	}
	b, err := os.ReadFile(newest)
	if err != nil {
		return nil
	}
	doc, err := ParseVDF(string(b))
	if err != nil {
		return nil
	}
	return doc.Get("UserLocalConfigStore").Get("Software").Get("Valve").Get("Steam").Get("apps")
}
