package epic

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// This file holds the records the old launcher keeps besides its .item files, and what both
// launchers need cleaned up before a game is registered.
//
//	Epic\UnrealEngineLauncher\LauncherInstalled.dat                       list of installed apps
//	Epic\EpicOnlineServicesShared\InstallHelper\InstalledItems\<id>.egi   later versions of the old
//	    launcher (LauncherUsingEOSH in the registry) trust these more than the .item files
//	<game>\.egstore\<id>.mancpn                                           which product the files are

// companion is the .mancpn next to a build manifest. The new launcher doesn't write it, so a
// package made there lacks it.
type companion struct {
	FormatVersion    int
	AppName          string
	CatalogItemId    string
	CatalogNamespace string
}

// epicRoot is %PROGRAMDATA%\Epic, seen from ...\Epic\EpicGamesLauncher\Data.
func (in Install) epicRoot() string { return filepath.Dir(filepath.Dir(in.Data)) }

func (in Install) datFile() string {
	return filepath.Join(in.epicRoot(), "UnrealEngineLauncher", "LauncherInstalled.dat")
}

func (in Install) helperDir() string {
	return filepath.Join(in.epicRoot(), "EpicOnlineServicesShared", "InstallHelper", "InstalledItems")
}

// change remembers how files looked, so a failed registration leaves nothing behind.
type change struct{ undo []func() }

func (c *change) write(path string, b []byte) error {
	was, e := os.ReadFile(path)
	if e != nil && !errors.Is(e, os.ErrNotExist) {
		return e
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	c.undo = append(c.undo, func() {
		if e == nil {
			_ = os.WriteFile(path, was, 0o644)
		} else {
			_ = os.Remove(path)
		}
	})
	return os.WriteFile(path, b, 0o644)
}

func (c *change) remove(path string) error {
	was, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if err := os.Remove(path); err != nil {
		return err
	}
	c.undo = append(c.undo, func() { _ = os.WriteFile(path, was, 0o644) })
	return nil
}

func (c *change) revert(to int) {
	for i := len(c.undo) - 1; i >= to; i-- {
		c.undo[i]()
	}
	c.undo = c.undo[:to]
}

// findManifest returns the build manifest of a game's main record. It is normally named after the
// installation; a copy that went through another tool may carry another name.
func findManifest(store string, recs []Record) string {
	p := filepath.Join(store, recs[0].ID+".manifest")
	if isFile(p) {
		return p
	}
	all, _ := filepath.Glob(filepath.Join(globEscape(store), "*.manifest"))
	for _, m := range all {
		var c companion
		b, err := os.ReadFile(strings.TrimSuffix(m, ".manifest") + ".mancpn")
		if err == nil && lenient(b, &c) && c.AppName == recs[0].App {
			return m
		}
	}
	if len(all) == 1 && len(recs) == 1 {
		return all[0]
	}
	return ""
}

func globEscape(p string) string {
	if os.PathSeparator == '\\' {
		return strings.ReplaceAll(p, "[", "[[]")
	}
	return strings.NewReplacer("[", `\[`, "*", `\*`, "?", `\?`).Replace(p)
}

// stale returns records that would compete with the ones being added: the same game listed for
// another folder (usually one that is long gone) or listed twice. Two records of one game make
// the launcher show it as not installed or as needing a repair.
func stale(have, recs []Record, ids map[string]string, dir string) []Record {
	now := map[string]string{}
	for _, r := range recs {
		now[r.App] = ids[r.ID]
	}
	gone := map[string]bool{}
	var out []Record
	for _, r := range have {
		if id, ok := now[r.App]; ok && !strings.EqualFold(id, r.ID) && ValidID(r.ID) {
			gone[r.ID] = true
			out = append(out, r)
		}
	}
	for _, r := range have { // add-ons that went with it
		if gone[r.Parent] && !gone[r.ID] && ValidID(r.ID) && !SamePath(r.Dir, dir) && !isDir(r.Dir) {
			out = append(out, r)
		}
	}
	return out
}

// updateDat brings the old launcher's list of installed apps up to date.
func (in Install) updateDat(c *change, recs []Record, dir, backup string) error {
	all := map[string]json.RawMessage{}
	old, err := os.ReadFile(in.datFile())
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	var list []json.RawMessage
	if len(bytes.TrimSpace(old)) > 0 {
		if err := json.Unmarshal(bytes.TrimPrefix(old, []byte("\ufeff")), &all); err != nil {
			return err // not understood, so not touched
		}
		if l := all["InstallationList"]; len(l) > 0 {
			if err := json.Unmarshal(l, &list); err != nil {
				return err
			}
		}
		if err := keep(backup, "LauncherInstalled.dat", old); err != nil {
			return err
		}
	}
	now := map[string]bool{}
	for _, r := range recs {
		now[r.App] = true
	}
	out := []any{}
	for _, l := range list {
		var e struct{ AppName string }
		if lenient(l, &e) && now[e.AppName] {
			continue
		}
		out = append(out, l)
	}
	for _, r := range recs {
		out = append(out, struct{ InstallLocation, NamespaceId, ItemId, ArtifactId, AppVersion, AppName string }{
			dir, r.Namespace, r.ItemID, r.App, r.Version, r.App})
	}
	b, err := json.Marshal(out)
	if err != nil {
		return err
	}
	all["InstallationList"] = b
	if b, err = json.MarshalIndent(all, "", "\t"); err != nil {
		return err
	}
	return c.write(in.datFile(), b)
}

// ticks counts the way .NET does: 100 ns steps since the year 1.
func ticks() int64 { return time.Now().UTC().Unix()*10_000_000 + 621_355_968_000_000_000 }

type helperRevision struct {
	Timestamp int64 `json:"timestamp"`
	Number    int64 `json:"number"`
}

// updateHelper writes the .egi records. revision is what the matching .item files have to carry.
func (in Install) updateHelper(c *change, recs, old []Record, ids map[string]string, dir, backup string) (revision string, err error) {
	at := in.helperDir()
	var rev helperRevision
	if b, err := os.ReadFile(filepath.Join(at, "Revision.json")); err == nil {
		_ = json.Unmarshal(b, &rev)
	}
	rev = helperRevision{ticks(), rev.Number + 1}
	revision = fmt.Sprintf("%016X%016X", rev.Timestamp, rev.Number)
	for _, r := range old {
		p := filepath.Join(at, r.ID+".egi")
		if b, err := os.ReadFile(p); err == nil {
			if err := keep(backup, r.ID+".egi", b); err != nil {
				return "", err
			}
		}
		if err := c.remove(p); err != nil {
			return "", err
		}
	}
	store := filepath.Join(dir, ".egstore")
	for _, r := range recs {
		id := ids[r.ID]
		p := filepath.Join(at, id+".egi")
		if b, err := os.ReadFile(p); err == nil {
			if err := keep(backup, id+".egi", b); err != nil {
				return "", err
			}
		}
		build := func(version, command, exe string, size int64) map[string]any {
			return map[string]any{"version": version, "launchCommand": command, "launchExe": exe, "prereqSHA1Hash": "", "buildSize": size}
		}
		set := r.Tags
		if set == nil {
			set = []string{}
		}
		b, err := json.MarshalIndent(map[string]any{"v4": map[string]any{
			"installationId": id, "state": "Installed", "revision": revision, "dir": dir, "metaDir": store,
			"manifestPath": filepath.Join(store, id+".manifest"), "pendingManifestPath": filepath.Join(store, "Pending", id+".manifest"),
			"platform": "Windows", "sandboxId": r.Namespace, "itemId": r.ItemID, "artifactId": r.App,
			"tags": set, "pendingTags": []string{}, "stagedVersion": "", "manifestUris": []string{},
			"manifestData": build(r.Version, r.Command, r.Executable, r.Size), "pendingManifestData": build("", "", "", 0),
		}}, "", "\t")
		if err != nil {
			return "", err
		}
		if err := c.write(p, b); err != nil {
			return "", err
		}
	}
	b, _ := json.Marshal(rev)
	return revision, c.write(filepath.Join(at, "Revision.json"), b)
}

// Owned reports whether a game is in the library of an account that uses the launcher here. The
// launcher shows installed games only when they are. known is false when that can't be told.
func (in Install) Owned(r Record) (owned, known bool) {
	if in.Kind != V2 || r.ItemID == "" {
		return false, false
	}
	files, _ := filepath.Glob(filepath.Join(globEscape(in.Data), "cache", "prod", "account", "*", "library-cache.json"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var l struct {
			Items []struct {
				AppID struct {
					ItemID string `json:"itemId"`
				} `json:"appId"`
			} `json:"items"`
		}
		if !lenient(b, &l) {
			continue
		}
		for _, i := range l.Items {
			if i.AppID.ItemID == "" {
				continue
			}
			known = true
			if i.AppID.ItemID == r.ItemID {
				return true, true
			}
		}
	}
	return false, known
}
