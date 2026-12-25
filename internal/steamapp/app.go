// Package steamapp glues the Steam engine to the interface: an HTTP API that the shell serves.
package steamapp

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"carryon/internal/common"
	"carryon/internal/drives"
	"carryon/internal/steam"
	"carryon/internal/steampack"
)

type App struct {
	Version string
	Pick    func() string // native folder dialog, may be nil
	Second  bool          // another CarryOn is already running

	recoverOnce sync.Once

	settings *common.Store
	gate     *common.Gate

	mu     sync.Mutex
	job    *job
	jobSeq int
	wake   map[chan struct{}]bool

	watchers atomic.Int32
	seen     atomic.Int64

	fontOnce sync.Once
	fonts    map[string]string
}

func New(version string, settings *common.Store, gate *common.Gate) *App {
	a := &App{Version: version, settings: settings, gate: gate, wake: map[chan struct{}]bool{}}
	a.seen.Store(time.Now().Unix())
	return a
}

// steam returns the client and every library on this computer.
func (a *App) steam() (steam.Install, []steam.Library) {
	custom := a.settings.Get().Steam
	in := steam.At(custom)
	if in.Root == "" {
		in = steam.Find()
	}
	return in, steam.Libraries(in, []string{custom})
}

// Recover undoes installs that a crash or power cut interrupted. It must not run next to
// another instance, whose unfinished install would look the same.
func (a *App) Recover() {
	if a.Second {
		return
	}
	a.recoverOnce.Do(func() {
		_, libs := a.steam()
		for _, l := range libs {
			steampack.Recover(l.SteamApps())
		}
	})
}

// Busy reports whether a transfer is running.
func (a *App) Busy() bool {
	a.mu.Lock()
	j := a.job
	a.mu.Unlock()
	if j == nil {
		return false
	}
	s := j.snapshot()
	return s.active()
}

// Idle returns how long no window has been connected.
func (a *App) Idle() time.Duration {
	if a.watchers.Load() > 0 || a.Busy() {
		return 0
	}
	return time.Since(time.Unix(a.seen.Load(), 0))
}

func (a *App) poke() {
	a.mu.Lock()
	for ch := range a.wake {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
	a.mu.Unlock()
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, err error) {
	code, detail := errorCode(err)
	if errors.Is(err, common.ErrBusy) {
		code, detail = "busy", ""
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": code, "detail": detail})
}

func body[T any](w http.ResponseWriter, r *http.Request) (T, bool) {
	var v T
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&v); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return v, false
	}
	return v, true
}

// Routes returns the API of this half of the program. The shell guards it.
func (a *App) Routes() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /api/state", a.getState)
	m.HandleFunc("GET /api/drives", a.getDrives)
	m.HandleFunc("GET /api/events", a.getEvents)
	m.HandleFunc("GET /api/cover/{appid}", a.getCover)
	m.HandleFunc("GET /api/package-cover/{set}", a.getPackageCover)
	m.HandleFunc("GET /api/fonts.css", a.getFontCSS)
	m.HandleFunc("GET /api/font/{weight}", a.getFont)

	m.HandleFunc("POST /api/settings", func(w http.ResponseWriter, r *http.Request) {
		change, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<16))
		if err != nil || a.settings.Patch(change) != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		reply(w, true)
	})
	m.HandleFunc("POST /api/pick-folder", func(w http.ResponseWriter, r *http.Request) {
		p := ""
		if a.Pick != nil {
			p = a.Pick()
		}
		reply(w, map[string]string{"path": p})
	})
	m.HandleFunc("POST /api/send", func(w http.ResponseWriter, r *http.Request) {
		if req, ok := body[sendRequest](w, r); ok {
			id, err := a.startJob("send", func(j *job) error { return a.send(j, req) })
			if err != nil {
				fail(w, err)
				return
			}
			reply(w, id)
		}
	})
	m.HandleFunc("POST /api/receive", func(w http.ResponseWriter, r *http.Request) {
		if req, ok := body[receiveRequest](w, r); ok {
			id, err := a.startJob("receive", func(j *job) error { return a.receive(j, req) })
			if err != nil {
				fail(w, err)
				return
			}
			reply(w, id)
		}
	})
	m.HandleFunc("POST /api/verify", func(w http.ResponseWriter, r *http.Request) {
		req, ok := body[struct {
			Set string `json:"set"`
		}](w, r)
		if !ok {
			return
		}
		id, err := a.startJob("verify", func(j *job) error { return a.verify(j, req.Set) })
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, id)
	})
	m.HandleFunc("POST /api/job/{action}", a.postJob)
	m.HandleFunc("POST /api/package/delete", a.deletePackage)
	m.HandleFunc("POST /api/steam/restart", func(w http.ResponseWriter, r *http.Request) {
		in, _ := a.steam()
		if in.Exe == "" {
			fail(w, errNoSteam)
			return
		}
		go func() {
			if steam.Running() {
				_ = steam.Shutdown(in)
				for i := 0; i < 200 && steam.Running(); i++ {
					time.Sleep(300 * time.Millisecond)
				}
			}
			_ = steam.Start(in)
		}()
		reply(w, true)
	})
	return m
}

type libraryView struct {
	Path  string `json:"path"`
	Free  int64  `json:"free"`
	Total int64  `json:"total"`
}

func (a *App) getState(w http.ResponseWriter, r *http.Request) {
	in, libs := a.steam()
	views := []libraryView{}
	for _, l := range libs {
		f, t := drives.Space(l.Path)
		views = append(views, libraryView{l.Path, f, t})
	}
	games := steam.Games(libs)
	steam.AddPlayed(in, games)
	reply(w, map[string]any{
		"version": a.Version, "steam": in.Root, "libraries": views, "games": games, "settings": a.settings.Get(),
	})
}

type partView struct {
	N     int    `json:"n"`
	Drive string `json:"drive"`
	Label string `json:"label"`
	Size  int64  `json:"size"`
}

type packageView struct {
	steampack.Info
	Parts    []partView `json:"parts"`
	Missing  []int      `json:"missing"` // part numbers that are not plugged in
	Complete bool       `json:"complete"`
	Stored   int64      `json:"stored"`
	start    map[int64]steampack.Part
}

// packages merges what the connected drives hold into one entry per package.
func packages(ds []drives.Drive) []*packageView {
	out := []*packageView{}
	var rs []string
	label := map[string]string{}
	for _, d := range ds {
		rs = append(rs, d.Path)
		label[d.Path] = d.Label
	}
	for _, f := range steampack.Scan(rs) {
		i := slices.IndexFunc(out, func(p *packageView) bool { return p.Set == f.Set })
		if i < 0 {
			out = append(out, &packageView{Info: f.Info, Parts: []partView{}, Missing: []int{}, start: map[int64]steampack.Part{}})
			i = len(out) - 1
		}
		for _, p := range f.Parts {
			if _, dup := out[i].start[p.Start]; dup {
				continue
			}
			out[i].start[p.Start] = p
			out[i].Stored += p.Stored
			out[i].Parts = append(out[i].Parts, partView{N: p.Part, Drive: f.Drive, Label: label[f.Drive], Size: p.Stored})
		}
	}
	for _, p := range out {
		slices.SortFunc(p.Parts, func(a, b partView) int { return a.N - b.N })
		pos, n := int64(0), 0
		for {
			q, ok := p.start[pos]
			if !ok {
				break
			}
			n++
			pos = q.End
		}
		p.Complete = pos == p.Size && n > 0
		if !p.Complete {
			// A gap has a known size only when a later part is present.
			have := map[int]bool{}
			top := 0
			last := false
			for _, q := range p.start {
				have[q.Part] = true
				top = max(top, q.Part)
				last = last || q.Last
			}
			if !last {
				top++
			}
			for i := 1; i <= top; i++ {
				if !have[i] {
					p.Missing = append(p.Missing, i)
				}
			}
		}
	}
	slices.SortStableFunc(out, func(a, b *packageView) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}

func (a *App) getDrives(w http.ResponseWriter, r *http.Request) {
	ds := drives.List()
	if r.URL.Query().Get("all") != "1" {
		ds = slices.DeleteFunc(ds, func(d drives.Drive) bool { return !d.External })
	}
	reply(w, map[string]any{"drives": ds, "packages": packages(ds)})
}

func (a *App) deletePackage(w http.ResponseWriter, r *http.Request) {
	req, ok := body[struct {
		Set string `json:"set"`
		App bool   `json:"app"` // also remove the program from drives without other games
	}](w, r)
	if !ok {
		return
	}
	if a.Busy() {
		w.WriteHeader(http.StatusConflict)
		return
	}
	for _, f := range steampack.Scan(roots()) {
		if f.Set == req.Set {
			if err := steampack.Remove(f.Dir); err != nil {
				fail(w, err)
				return
			}
			if req.App {
				if err := common.RemoveSelf(f.Drive); err != nil {
					fail(w, err)
					return
				}
			}
		}
	}
	reply(w, true)
}

func (a *App) postJob(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	j := a.job
	a.mu.Unlock()
	if j == nil {
		w.WriteHeader(http.StatusConflict)
		return
	}
	switch r.PathValue("action") {
	case "pause":
		j.pause()
	case "resume":
		j.unpause()
	case "cancel":
		j.cancel()
	case "skip":
		select {
		case j.skip <- struct{}{}:
		default:
		}
	case "drive":
		req, ok := body[struct {
			Path string `json:"path"`
		}](w, r)
		if !ok {
			return
		}
		select {
		case j.pick <- req.Path:
		case <-time.After(2 * time.Second):
		}
	case "free":
		if err := j.freeUsed(); err != nil {
			fail(w, err)
			return
		}
	case "dismiss":
		if s := j.snapshot(); !s.active() {
			a.mu.Lock()
			if a.job == j {
				a.job = nil
			}
			a.mu.Unlock()
			a.poke()
		}
	default:
		http.NotFound(w, r)
		return
	}
	reply(w, true)
}

// getEvents streams job snapshots (server-sent events).
func (a *App) getEvents(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no streaming", http.StatusInternalServerError)
		return
	}
	ch := make(chan struct{}, 1)
	a.mu.Lock()
	a.wake[ch] = true
	a.mu.Unlock()
	a.watchers.Add(1)
	defer func() {
		a.mu.Lock()
		delete(a.wake, ch)
		a.mu.Unlock()
		a.watchers.Add(-1)
		a.seen.Store(time.Now().Unix())
	}()
	w.Header().Set("Content-Type", "text/event-stream")
	send := func() bool {
		a.mu.Lock()
		j := a.job
		a.mu.Unlock()
		b := []byte("null")
		if j != nil {
			b, _ = json.Marshal(j.snapshot())
		}
		if _, err := fmt.Fprintf(w, "data: %s\n\n", b); err != nil {
			return false
		}
		fl.Flush()
		return true
	}
	beat := time.NewTicker(5 * time.Second)
	defer beat.Stop()
	for send() {
		select {
		case <-ch:
			time.Sleep(60 * time.Millisecond) // join bursts of changes into one update
			select {
			case <-ch:
			default:
			}
		case <-beat.C:
		case <-r.Context().Done():
			return
		}
	}
}

func serveImage(w http.ResponseWriter, r *http.Request, p string) {
	b, err := os.ReadFile(p)
	if p == "" || err != nil || !strings.HasPrefix(http.DetectContentType(b), "image/") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", http.DetectContentType(b))
	w.Header().Set("Cache-Control", "private, max-age=3600")
	_, _ = w.Write(b)
}

func (a *App) getCover(w http.ResponseWriter, r *http.Request) {
	in, _ := a.steam()
	serveImage(w, r, steam.CoverPath(in, r.PathValue("appid")))
}

func (a *App) getPackageCover(w http.ResponseWriter, r *http.Request) {
	for _, f := range steampack.Scan(roots()) {
		if f.Set == r.PathValue("set") {
			serveImage(w, r, filepath.Join(f.Dir, "cover.jpg"))
			return
		}
	}
	http.NotFound(w, r)
}

func (a *App) fontFiles() map[string]string {
	a.fontOnce.Do(func() {
		in, libs := a.steam()
		a.fonts = steam.FontFiles(in, libs)
	})
	return a.fonts
}

// getFontCSS declares only the weights that exist, so the browser derives the others from them.
func (a *App) getFontCSS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css")
	for _, x := range []struct{ weight, local string }{
		{"300", "Motiva Sans Light"}, {"400", "Motiva Sans"}, {"500", "Motiva Sans Medium"}, {"700", "Motiva Sans Bold"},
	} {
		if a.fontFiles()[x.weight] != "" {
			fmt.Fprintf(w, "@font-face{font-family:\"Motiva Sans\";font-weight:%s;src:local(%q),url(font/%s)}\n", x.weight, x.local, x.weight)
		}
	}
}

func (a *App) getFont(w http.ResponseWriter, r *http.Request) {
	p := a.fontFiles()[r.PathValue("weight")]
	if p == "" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeFile(w, r, p)
}
