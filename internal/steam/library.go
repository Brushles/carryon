package steam

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

// Steam's EAppState bits that matter here.
const (
	stateUpdateRequired = 2
	stateFullyInstalled = 4
	// UpdateRunning, UpdatePaused, UpdateStarted, Uninstalling, Reconfiguring,
	// Validating, AddingFiles, Preallocating, Downloading, Staging, Committing, UpdateStopping
	stateBusy = 256 | 512 | 1024 | 2048 | 65536 | 131072 | 262144 | 524288 | 1048576 | 2097152 | 4194304 | 8388608
)

// Install describes a Steam client installation.
type Install struct {
	Root string // folder that holds steam.exe
	Exe  string // full path to steam.exe
}

// Library is one Steam library folder (the folder that contains "steamapps").
type Library struct {
	Path string `json:"path"`
}

func (l Library) SteamApps() string { return SteamAppsDir(l.Path) }

// Game is one installed app found through its appmanifest file.
type Game struct {
	AppID      string `json:"appid"`
	Name       string `json:"name"`
	InstallDir string `json:"installdir"`
	Library    string `json:"library"`
	Size       int64  `json:"size"`
	BuildID    string `json:"buildid"`
	NeedUpdate bool   `json:"needUpdate"`
	Busy       bool   `json:"busy"`       // Steam is updating/validating it right now
	Complete   bool   `json:"complete"`   // fully installed
	Manifest   string `json:"-"`          // path of the .acf file
	Played     int64  `json:"played"`     // seconds, 0 when unknown
	LastPlayed int64  `json:"lastPlayed"` // Unix time, 0 when unknown
}

// Dir is the folder with the game's files.
func (g Game) Dir() string {
	return filepath.Join(SteamAppsDir(g.Library), "common", g.InstallDir)
}

// SteamAppsDir finds the "steamapps" folder of a library regardless of letter case.
func SteamAppsDir(lib string) string {
	p := filepath.Join(lib, "steamapps")
	if runtime.GOOS == "windows" {
		return p
	}
	if _, err := os.Stat(p); err != nil {
		if q := filepath.Join(lib, "SteamApps"); isDir(q) {
			return q
		}
	}
	return p
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.Mode().IsRegular()
}

// NormalizeLibrary accepts what a person is likely to point at (the Steam folder, a library
// folder, its steamapps or steamapps\common) and returns the library folder, or "".
func NormalizeLibrary(p string) string {
	if strings.TrimSpace(p) == "" {
		return ""
	}
	p = filepath.Clean(strings.Trim(strings.TrimSpace(p), `"`))
	for i := 0; i < 3; i++ {
		if isDir(filepath.Join(p, "steamapps")) || isDir(filepath.Join(p, "SteamApps")) {
			return p
		}
		p = filepath.Dir(p)
	}
	return ""
}

// Libraries lists every library folder that exists on this computer.
func Libraries(in Install, extra []string) []Library {
	var out []Library
	seen := map[string]bool{}
	add := func(p string) {
		if p == "" {
			return
		}
		p = filepath.Clean(p)
		key := p
		if runtime.GOOS == "windows" {
			key = strings.ToLower(p)
		}
		if seen[key] || !isDir(SteamAppsDir(p)) {
			return
		}
		seen[key] = true
		out = append(out, Library{Path: p})
	}
	add(in.Root)
	if in.Root != "" {
		for _, f := range []string{
			filepath.Join(SteamAppsDir(in.Root), "libraryfolders.vdf"),
			filepath.Join(in.Root, "config", "libraryfolders.vdf"),
		} {
			b, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			doc, err := ParseVDF(string(b))
			if err != nil {
				continue
			}
			lf := doc.Get("libraryfolders")
			if lf == nil {
				continue
			}
			for _, c := range lf.Children {
				if _, err := strconv.Atoi(c.Key); err != nil {
					continue
				}
				if c.IsObject {
					add(c.Str("path"))
				} else {
					add(c.Value) // format used before 2021
				}
			}
		}
	}
	for _, e := range extra {
		add(NormalizeLibrary(e))
	}
	return out
}

var reManifest = regexp.MustCompile(`(?i)^appmanifest_(\d+)\.acf$`)

// ReadManifest parses one appmanifest file.
func ReadManifest(path, library string) (Game, *Node, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Game{}, nil, err
	}
	doc, err := ParseVDF(string(b))
	if err != nil {
		return Game{}, nil, err
	}
	st := doc.Get("AppState")
	if st == nil {
		return Game{}, nil, errVDF
	}
	flags, _ := strconv.Atoi(st.Str("StateFlags"))
	size, _ := strconv.ParseInt(st.Str("SizeOnDisk"), 10, 64)
	g := Game{
		AppID:      st.Str("appid"),
		Name:       st.Str("name"),
		InstallDir: st.Str("installdir"),
		Library:    library,
		Size:       size,
		BuildID:    st.Str("buildid"),
		NeedUpdate: flags&stateUpdateRequired != 0,
		Busy:       flags&stateBusy != 0,
		Complete:   flags&stateFullyInstalled != 0,
		Manifest:   path,
	}
	if g.Name == "" {
		g.Name = g.InstallDir
	}
	return g, doc, nil
}

// Games lists installed games in all libraries, sorted by name.
func Games(libs []Library) []Game {
	out := []Game{}
	for _, l := range libs {
		entries, err := os.ReadDir(l.SteamApps())
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !reManifest.MatchString(e.Name()) {
				continue
			}
			g, _, err := ReadManifest(filepath.Join(l.SteamApps(), e.Name()), l.Path)
			if err != nil || !ValidAppID(g.AppID) || !ValidDirName(g.InstallDir) || !isDir(g.Dir()) {
				continue
			}
			out = append(out, g)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

var reAppID = regexp.MustCompile(`^[0-9]{1,10}$`)

// ValidAppID reports whether s is a plain numeric Steam app id.
func ValidAppID(s string) bool { return reAppID.MatchString(s) }

// ValidDirName reports whether s is safe to use as a single folder name on Windows.
func ValidDirName(s string) bool {
	if s == "" || len(s) > 240 || s == "." || s == ".." || strings.HasSuffix(s, ".") || strings.HasSuffix(s, " ") {
		return false
	}
	for _, r := range s {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return false
		}
	}
	return !reservedName(s)
}

func reservedName(s string) bool {
	base := strings.ToUpper(s)
	if i := strings.IndexByte(base, '.'); i >= 0 {
		base = base[:i]
	}
	base = strings.TrimRight(base, " ")
	switch base {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	if len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) {
		return base[3] >= '1' && base[3] <= '9'
	}
	return false
}

var reDepotManifest = regexp.MustCompile(`^\d+_\d+\.manifest$`)

// ValidDepotManifest reports whether s looks like "<depot>_<gid>.manifest".
func ValidDepotManifest(s string) bool { return reDepotManifest.MatchString(s) }

// DepotManifests returns the cached depot manifests that belong to the installed build. Having
// them on the target lets Steam verify the files without asking the network for them.
func DepotManifests(in Install, app *Node) []string {
	var out []string
	if in.Root == "" {
		return out
	}
	deps := app.Get("AppState").Get("InstalledDepots")
	if deps == nil {
		return out
	}
	for _, d := range deps.Children {
		gid := d.Str("manifest")
		name := d.Key + "_" + gid + ".manifest"
		if gid == "" || !ValidDepotManifest(name) {
			continue
		}
		p := filepath.Join(in.Root, "depotcache", name)
		if isFile(p) {
			out = append(out, p)
		}
	}
	return out
}

// LocalizeManifest adapts a manifest from another computer to this one.
func LocalizeManifest(text, steamExe string) (string, error) {
	doc, err := ParseVDF(text)
	if err != nil {
		return "", err
	}
	st := doc.Get("AppState")
	if st == nil {
		return "", errVDF
	}
	flags, _ := strconv.Atoi(st.Str("StateFlags"))
	keep := stateFullyInstalled | flags&stateUpdateRequired
	st.Set("StateFlags", strconv.Itoa(keep))
	if st.Get("LauncherPath") != nil && steamExe != "" {
		st.Set("LauncherPath", steamExe)
	}
	return doc.Format(), nil
}

// CoverPath finds portrait artwork that Steam already cached for the app ("" when there is none).
func CoverPath(in Install, appid string) string {
	if in.Root == "" || !ValidAppID(appid) {
		return ""
	}
	cache := filepath.Join(in.Root, "appcache", "librarycache")
	for _, n := range []string{"_library_600x900.jpg", "_library_600x900.png", "_library_capsule.jpg"} {
		if p := filepath.Join(cache, appid+n); isFile(p) {
			return p
		}
	}
	// Newer clients: librarycache\<appid>\[<hash>\]library_600x900.jpg
	dir := filepath.Join(cache, appid)
	found := map[string]string{}
	scan := func(d string) []os.DirEntry {
		es, _ := os.ReadDir(d)
		for _, e := range es {
			n := strings.ToLower(e.Name())
			if !e.IsDir() && found[n] == "" {
				found[n] = filepath.Join(d, e.Name())
			}
		}
		return es
	}
	for _, e := range scan(dir) {
		if e.IsDir() {
			scan(filepath.Join(dir, e.Name()))
		}
	}
	for _, n := range []string{"library_600x900.jpg", "library_600x900.png", "library_capsule.jpg", "library_600x900_2x.jpg"} {
		if found[n] != "" {
			return found[n]
		}
	}
	return ""
}

// FontFiles looks for the Motiva Sans files that ship with the Steam client on this computer.
// The font is proprietary, so CarryOn never bundles it: it only uses the copy Steam installed.
// The result maps a CSS weight ("300", "400", "500", "700") to a file.
func FontFiles(in Install, libs []Library) map[string]string {
	out := map[string]string{}
	take := func(path string) {
		n := strings.ToLower(filepath.Base(path))
		if !strings.Contains(n, "motiva") || !(strings.HasSuffix(n, ".ttf") || strings.HasSuffix(n, ".otf") || strings.HasSuffix(n, ".woff2") || strings.HasSuffix(n, ".woff")) {
			return
		}
		if strings.Contains(n, "italic") || strings.Contains(n, "black") || strings.Contains(n, "extrabold") {
			return
		}
		w := "400"
		switch {
		case strings.Contains(n, "thin"):
			return
		case strings.Contains(n, "light"):
			w = "300"
		case strings.Contains(n, "medium"):
			w = "500"
		case strings.Contains(n, "bold"):
			w = "700"
		}
		if out[w] == "" {
			out[w] = path
		}
	}
	var roots []string
	if in.Root != "" {
		for _, d := range []string{"clientui", "steamui", "resource", "public", "tenfoot"} {
			roots = append(roots, filepath.Join(in.Root, d))
		}
	}
	for _, l := range libs {
		roots = append(roots, filepath.Join(l.SteamApps(), "common", "SteamVR", "resources", "webinterface", "fonts"))
	}
	for _, r := range roots {
		visited := 0
		_ = filepath.WalkDir(r, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if visited++; visited > 40000 {
				return filepath.SkipAll
			}
			if !d.IsDir() {
				take(p)
			}
			return nil
		})
		if out["400"] != "" && out["700"] != "" {
			break
		}
	}
	return out
}
