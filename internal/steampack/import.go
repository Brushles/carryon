package steampack

import (
	"bytes"
	"context"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/klauspost/compress/zstd"

	"carryon/internal/steam"
)

// Staging is a half-finished import. Files are unpacked next to the final folder and only
// moved into place by Commit, so a cancelled or failed import never leaves a broken game.
type Staging struct {
	Index *Index
	dir   string // <steamapps>\common\.carryon-<set>
	apps  string // steamapps of the target library
	steam string // Steam root, for depotcache
}

func (s *Staging) root(r string) string {
	if r == RootDepot {
		return filepath.Join(s.dir, "depotcache")
	}
	return filepath.Join(s.dir, "game")
}

func (s *Staging) path(f File) string {
	return filepath.Join(s.root(f.Root), filepath.FromSlash(f.Path))
}

// Discard removes everything that was unpacked.
func (s *Staging) Discard() { _ = os.RemoveAll(s.dir) }

// Unpack reads all parts in order and verifies every block.
func Unpack(ctx context.Context, ix *Index, steamApps, steamRoot string, h Hooks) (st *Staging, err error) {
	if err := ix.Validate(); err != nil {
		return nil, err
	}
	st = &Staging{Index: ix, apps: steamApps, steam: steamRoot,
		dir: filepath.Join(steamApps, "common", ".carryon-"+ix.AppID+"-"+ix.Set)}
	st.Discard()
	if err := os.MkdirAll(st.root(RootGame), 0o755); err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			st.Discard()
			st = nil
		}
	}()
	for _, d := range ix.Dirs {
		if err := os.MkdirAll(filepath.Join(st.root(RootGame), filepath.FromSlash(d)), 0o755); err != nil {
			return st, err
		}
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	n := workers()
	pl := newPool()
	order := make(chan *block, n*2)
	work := make(chan *block, n*2)
	var wg sync.WaitGroup
	defer wg.Wait()
	defer cancel()

	// done tells the reader that the writer has consumed a whole part, so asking for the next
	// drive (and unplugging this one) is safe.
	type marker struct {
		part  Part
		drive string
	}
	parts := make(chan marker, 1)
	consumed := make(chan struct{})

	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(order)
		defer close(work)
		fail := func(err error) {
			b := pl.get()
			b.err = err
			close(b.ready)
			select {
			case order <- b:
			case <-ctx.Done():
			}
		}
		pos := int64(0)
		for num := 1; ; num++ {
			dir, p, err := h.NextPart(ctx, num, pos)
			if err != nil {
				fail(err)
				return
			}
			if p.Start != pos {
				fail(ErrCorrupt)
				return
			}
			pos, err = readPart(ctx, dir, p, pos, pl, order, work, openPlain)
			if err != nil {
				fail(driveErr(err, dir))
				return
			}
			select {
			case parts <- marker{p, dir}:
			case <-ctx.Done():
				return
			}
			end := pl.get()
			end.sealed = true // end-of-part mark
			close(end.ready)
			select {
			case order <- end:
			case <-ctx.Done():
				return
			}
			select {
			case <-consumed:
			case <-ctx.Done():
				return
			}
			if pos == ix.Size {
				return
			}
			if p.Last {
				fail(ErrCorrupt)
				return
			}
		}
	}()

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			dec, _ := zstd.NewReader(nil, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(4*BlockSize))
			defer dec.Close()
			for b := range work {
				b.err = open(b, dec)
				close(b.ready)
			}
		}()
	}

	w := &dstWriter{st: st, made: map[string]bool{}}
	defer w.close()
	cur := cursor{files: ix.Files}
	if ix.Size == 0 {
		if err := w.write(nil, cur.next(0)); err != nil {
			return st, err
		}
	}
	total := int64(0)
	for {
		var b *block
		var ok bool
		select {
		case b, ok = <-order:
		case <-ctx.Done():
			return st, ctx.Err()
		}
		if !ok {
			break
		}
		select {
		case <-b.ready:
		case <-ctx.Done():
			return st, ctx.Err()
		}
		if b.err != nil {
			return st, b.err
		}
		if b.sealed {
			m := <-parts
			if h.PartDone != nil {
				h.PartDone(m.part, m.drive)
			}
			consumed <- struct{}{}
			pl.put(b)
			continue
		}
		if h.Gate != nil {
			if err := h.Gate(ctx); err != nil {
				return st, err
			}
		}
		b.segs = cur.next(int(b.hdr.Raw))
		if err := w.write(b.out[:b.hdr.Raw], b.segs); err != nil {
			if isFull(err) {
				err = ErrNoSpace
			}
			return st, err
		}
		total += int64(b.hdr.Raw)
		report(h, ix, b)
		pl.put(b)
	}
	if err := ctx.Err(); err != nil {
		return st, err
	}
	if total != ix.Size {
		return st, ErrCorrupt
	}
	return st, w.close()
}

func openPlain(path string) (io.ReadCloser, error) { return os.Open(path) }

func readPart(ctx context.Context, dir string, p Part, pos int64, pl *pool, order, work chan *block,
	open func(string) (io.ReadCloser, error)) (int64, error) {
	if p.Volumes > 1<<16 {
		return pos, ErrCorrupt
	}
	for v := 0; v < p.Volumes; v++ {
		f, err := open(filepath.Join(dir, volumeName(p.Part, v)))
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				err = ErrCorrupt
			}
			return pos, err
		}
		pos, err = readVolume(ctx, f, p, pos, pl, order, work)
		f.Close()
		if err != nil {
			return pos, err
		}
	}
	if pos != p.End {
		return pos, ErrCorrupt
	}
	return pos, nil
}

func readVolume(ctx context.Context, f io.Reader, p Part, pos int64, pl *pool, order, work chan *block) (int64, error) {
	var hb [headerSize]byte
	for {
		if _, err := io.ReadFull(f, hb[:]); err == io.EOF {
			return pos, nil
		} else if err != nil {
			return pos, torn(err)
		}
		h, err := parseHeader(hb[:])
		if err != nil {
			return pos, err
		}
		if h.Offset != pos || pos+int64(h.Raw) > p.End {
			return pos, ErrCorrupt
		}
		b := pl.get()
		b.hdr = h
		if cap(b.zbuf) < maxStored {
			b.zbuf = make([]byte, 0, headerSize+maxStored)
		}
		b.zbuf = b.zbuf[:h.Stored]
		if _, err := io.ReadFull(f, b.zbuf); err != nil {
			return pos, torn(err)
		}
		pos += int64(h.Raw)
		for _, c := range []chan *block{order, work} {
			select {
			case c <- b:
			case <-ctx.Done():
				return pos, ctx.Err()
			}
		}
	}
}

func torn(err error) error {
	if err == io.ErrUnexpectedEOF || err == io.EOF {
		return ErrCorrupt
	}
	return err
}

func open(b *block, dec *zstd.Decoder) error {
	b.out = b.zbuf
	if b.hdr.Flags&flagZstd != 0 {
		out, err := dec.DecodeAll(b.zbuf, b.buf[:0])
		if err != nil || len(out) != int(b.hdr.Raw) {
			return ErrCorrupt
		}
		b.out = out
	}
	if crc32.Checksum(b.out, castagnoli) != b.hdr.Sum {
		return ErrCorrupt
	}
	return nil
}

type dstWriter struct {
	st   *Staging
	made map[string]bool
	f    *os.File
	open int
}

func (w *dstWriter) close() error {
	if w.f == nil {
		return nil
	}
	err := w.f.Close()
	w.f = nil
	return err
}

func (w *dstWriter) create(i int) (*os.File, error) {
	f := w.st.Index.Files[i]
	p := w.st.path(f)
	out, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	if f.Size > 1<<20 { // reserve the space up front: less fragmentation, early "disk full"
		if err := out.Truncate(f.Size); err != nil {
			out.Close()
			return nil, err
		}
	}
	return out, nil
}

func (w *dstWriter) mkdirs(segs []segment) error {
	for _, s := range segs {
		if s.off != 0 {
			continue
		}
		d := filepath.Dir(w.st.path(w.st.Index.Files[s.file]))
		if w.made[d] {
			continue
		}
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
		w.made[d] = true
	}
	return nil
}

func (w *dstWriter) stamp(i int) {
	f := w.st.Index.Files[i]
	t := time.Unix(f.Time, 0)
	_ = os.Chtimes(w.st.path(f), t, t)
}

func (w *dstWriter) write(data []byte, segs []segment) error {
	if err := w.mkdirs(segs); err != nil {
		return err
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, smallFiles)
	errs := make(chan error, len(segs))
	var first error
	for _, s := range segs {
		size := w.st.Index.Files[s.file].Size
		if s.off == 0 && int64(s.n) == size {
			wg.Add(1)
			sem <- struct{}{}
			go func(s segment) {
				defer func() { <-sem; wg.Done() }()
				f, err := w.create(s.file)
				if err == nil {
					_, err = f.Write(data[s.at : s.at+s.n])
					if e := f.Close(); err == nil {
						err = e
					}
				}
				if err != nil {
					errs <- err
					return
				}
				w.stamp(s.file)
			}(s)
			continue
		}
		if s.off == 0 {
			f, err := w.create(s.file)
			if err != nil {
				first = err
				break
			}
			w.f, w.open = f, s.file
		}
		if w.f == nil || w.open != s.file {
			first = ErrCorrupt
			break
		}
		if _, err := w.f.WriteAt(data[s.at:s.at+s.n], s.off); err != nil {
			first = err
			break
		}
		if s.off+int64(s.n) == size {
			if err := w.close(); err != nil {
				first = err
				break
			}
			w.stamp(s.file)
		}
	}
	wg.Wait()
	if first != nil {
		return first
	}
	select {
	case err := <-errs:
		return err
	default:
		return nil
	}
}

// keepLimit is the largest replaced file worth keeping. Saves and settings are far smaller;
// anything bigger is game data that Steam can restore.
const keepLimit = 32 << 20

// BackupFolder sits next to the game libraries and holds files that an install replaced.
const BackupFolder = "carryon-backup"

const journalName = "merge.json"

type journal struct {
	InstallDir string `json:"installdir"`
}

// Commit moves the unpacked files into the library and then writes the app manifest, which is
// what makes Steam see the game.
//
// An existing folder is merged: same files are replaced, extra ones (mods, saves) stay. Old
// files are only moved aside until everything has succeeded. Any failure puts them back, and
// Recover does the same after a crash. Small files that differ, which may be saves or settings,
// end up in the backup folder whose path is returned.
func (s *Staging) Commit(manifest string) (kept string, err error) {
	game := filepath.Join(s.apps, "common", s.Index.InstallDir)
	acf := filepath.Join(s.apps, "appmanifest_"+s.Index.AppID+".acf")
	tmp := filepath.Join(s.dir, "appmanifest.acf")
	old := filepath.Join(s.dir, "old")
	if err := os.WriteFile(tmp, []byte(manifest), 0o644); err != nil {
		return "", err
	}

	type move struct{ from, to string }
	var done []move
	do := func(from, to string) error {
		err := os.Rename(from, to)
		if errors.Is(err, os.ErrNotExist) {
			if err = os.MkdirAll(filepath.Dir(to), 0o755); err == nil {
				err = os.Rename(from, to)
			}
		}
		if err == nil {
			done = append(done, move{from, to})
		}
		return err
	}
	defer func() {
		if err != nil {
			for i := len(done) - 1; i >= 0; i-- {
				_ = os.Rename(done[i].to, done[i].from)
			}
			_ = os.Remove(filepath.Join(s.dir, journalName))
		}
	}()

	var replaced []File
	if _, e := os.Lstat(game); errors.Is(e, os.ErrNotExist) {
		if err := do(s.root(RootGame), game); err != nil {
			return "", err
		}
	} else {
		if err := writeJSON(filepath.Join(s.dir, journalName), journal{s.Index.InstallDir}); err != nil {
			return "", err
		}
		for _, f := range s.Index.Files {
			if f.Root != RootGame {
				continue
			}
			rel := filepath.FromSlash(f.Path)
			to := filepath.Join(game, rel)
			if st, e := os.Lstat(to); e == nil {
				if st.IsDir() {
					return "", &os.PathError{Op: "replace", Path: to, Err: errors.New("a folder is in the way")}
				}
				if err := do(to, filepath.Join(old, rel)); err != nil {
					return "", err
				}
				replaced = append(replaced, f)
			}
			if err := do(s.path(f), to); err != nil {
				return "", err
			}
		}
		for _, d := range s.Index.Dirs {
			if err := os.MkdirAll(filepath.Join(game, filepath.FromSlash(d)), 0o755); err != nil {
				return "", err
			}
		}
	}
	if _, e := os.Lstat(acf); e == nil {
		if err := do(acf, filepath.Join(s.dir, "old.acf")); err != nil {
			return "", err
		}
	}
	if err := do(tmp, acf); err != nil {
		return "", err
	}

	// From here on the install counts as done; nothing below may undo it.
	_ = os.Remove(filepath.Join(s.dir, journalName))
	if s.steam != "" {
		cache := filepath.Join(s.steam, "depotcache")
		for _, f := range s.Index.Files {
			if f.Root == RootDepot { // only a cache: failing here is harmless
				to := filepath.Join(cache, f.Path)
				if _, err := os.Stat(to); err != nil {
					_ = os.MkdirAll(cache, 0o755)
					_ = copyFile(s.path(f), to)
				}
			}
		}
	}
	if keepChanged(old, game, replaced) {
		kept = filepath.Join(s.apps, BackupFolder, s.Index.InstallDir+" "+time.Now().Format("2006-01-02 150405"))
		if os.MkdirAll(filepath.Dir(kept), 0o755) != nil || os.Rename(old, kept) != nil {
			return old, nil // stays where it is rather than being deleted
		}
	}
	s.Discard()
	return kept, nil
}

// keepChanged deletes replaced files that are identical to the new ones or too big to be saves,
// and reports whether anything is left.
func keepChanged(old, game string, replaced []File) bool {
	var wg sync.WaitGroup
	var mu sync.Mutex
	left := false
	sem := make(chan struct{}, smallFiles)
	for _, f := range replaced {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer func() { <-sem; wg.Done() }()
			rel := filepath.FromSlash(f.Path)
			was := filepath.Join(old, rel)
			st, err := os.Stat(was)
			if err != nil {
				return
			}
			if st.Size() > keepLimit || (st.Size() == f.Size && sameContent(was, filepath.Join(game, rel))) {
				_ = os.Remove(was)
				return
			}
			mu.Lock()
			left = true
			mu.Unlock()
		}()
	}
	wg.Wait()
	if left {
		removeEmpty(old)
	}
	return left
}

func sameContent(a, b string) bool {
	x, err := os.ReadFile(a)
	if err != nil {
		return false
	}
	y, err := os.ReadFile(b)
	return err == nil && bytes.Equal(x, y)
}

func removeEmpty(dir string) {
	es, _ := os.ReadDir(dir)
	for _, e := range es {
		if e.IsDir() {
			p := filepath.Join(dir, e.Name())
			removeEmpty(p)
			_ = os.Remove(p) // only succeeds when empty
		}
	}
}

// Recover cleans up after a crash or power cut in the middle of an install. If files of an
// existing game had been moved aside, they go back first.
func Recover(steamApps string) {
	common := filepath.Join(steamApps, "common")
	es, _ := os.ReadDir(common)
	for _, e := range es {
		if !e.IsDir() || !(strings.HasPrefix(e.Name(), ".carryon-") || strings.HasPrefix(e.Name(), ".walizka-")) {
			continue
		}
		dir := filepath.Join(common, e.Name())
		var j journal
		if err := readJSON(filepath.Join(dir, journalName), 1<<20, &j); err == nil && steam.ValidDirName(j.InstallDir) {
			if !putBack(filepath.Join(dir, "old"), filepath.Join(common, j.InstallDir)) {
				continue // keep the files, try again next time
			}
			acf := filepath.Join(dir, "old.acf")
			if b, err := os.ReadFile(acf); err == nil {
				if doc, err := steam.ParseVDF(string(b)); err == nil {
					if id := doc.Get("AppState").Str("appid"); steam.ValidAppID(id) {
						_ = os.Rename(acf, filepath.Join(steamApps, "appmanifest_"+id+".acf"))
					}
				}
			}
		} else if es, _ := os.ReadDir(filepath.Join(dir, "old")); len(es) > 0 {
			continue // finished install whose backup could not be moved: not ours to delete
		}
		_ = os.RemoveAll(dir)
	}
}

func putBack(from, to string) bool {
	es, err := os.ReadDir(from)
	if err != nil {
		return errors.Is(err, os.ErrNotExist)
	}
	ok := true
	for _, e := range es {
		a, b := filepath.Join(from, e.Name()), filepath.Join(to, e.Name())
		if e.IsDir() {
			ok = putBack(a, b) && ok
			continue
		}
		_ = os.MkdirAll(to, 0o755)
		_ = os.Chmod(b, 0o644) // clears the read-only attribute of the file being replaced
		ok = os.Rename(a, b) == nil && ok
	}
	return ok
}

func copyFile(from, to string) error {
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, b, 0o644)
}
