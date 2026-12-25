// Package steampack turns a Steam game into a package that can span several drives, and back.
//
// Layout on each drive:
//
//	CarryOn\<appid>-<set>\info.json          what this is (small, read when listing drives)
//	CarryOn\<appid>-<set>\index.json         every file with size and time, plus the app manifest
//	CarryOn\<appid>-<set>\cover.jpg          artwork, optional
//	CarryOn\<appid>-<set>\part-001.000.wlz   data volumes, each below FAT32's 4 GiB limit
//	CarryOn\<appid>-<set>\part-001.json      written last, so it marks a finished part
//
// All files are joined into one logical stream that is cut into 4 MiB blocks. A part holds a
// contiguous range of that stream. Because blocks ignore file borders, one huge game file can
// be split between two sticks and small files don't slow the transfer down.
package steampack

import (
	"encoding/binary"
	"errors"
	"hash/crc32"
	"path"
	"strings"
	"time"

	"carryon/internal/steam"
)

const (
	FormatVersion = 1
	// OldFolder is where packages went while the program was still called Walizka (Polish for
	// "suitcase", hence the .wlz files). They are still read.
	OldFolder  = "Walizka"
	Folder     = "CarryOn"
	BlockSize  = 4 << 20
	headerSize = 32
	maxStored  = BlockSize + 1<<16
	flagZstd   = 1
)

// Roots a file can belong to.
const (
	RootGame  = ""  // steamapps\common\<installdir>
	RootDepot = "d" // <steam>\depotcache
)

// Error codes are stable strings; the interface translates them.
var (
	ErrCorrupt     = errors.New("corrupt")       // checksum or structure mismatch
	ErrChanged     = errors.New("source_change") // a game file changed while copying
	ErrFormat      = errors.New("newer_format")  // made by a newer CarryOn
	ErrUnsafePath  = errors.New("unsafe_path")   // index points outside the game folder
	ErrNoSpace     = errors.New("no_space")
	ErrDriveGone   = errors.New("drive_gone")
	ErrNothingHere = errors.New("empty_game")
)

type Info struct {
	Format     int       `json:"format"`
	Set        string    `json:"set"`
	AppID      string    `json:"appid"`
	Name       string    `json:"name"`
	InstallDir string    `json:"installdir"`
	BuildID    string    `json:"buildid"`
	Size       int64     `json:"size"`
	FileCount  int       `json:"files"`
	Created    time.Time `json:"created"`
}

type File struct {
	Root string `json:"r,omitempty"`
	Path string `json:"p"` // slash separated, relative to the root
	Size int64  `json:"s"`
	Time int64  `json:"t"`
}

type Index struct {
	Info
	Manifest string   `json:"manifest"`
	Files    []File   `json:"list"`
	Dirs     []string `json:"dirs,omitempty"` // empty folders
	Skipped  []string `json:"-"`              // links and junctions that were not followed
}

type Part struct {
	Set     string `json:"set"`
	Part    int    `json:"part"`
	Start   int64  `json:"start"`
	End     int64  `json:"end"`
	Last    bool   `json:"last"`
	Volumes int    `json:"volumes"`
	Stored  int64  `json:"stored"`
}

var castagnoli = crc32.MakeTable(crc32.Castagnoli)

type blockHeader struct {
	Flags  uint32
	Offset int64
	Raw    uint32
	Stored uint32
	Sum    uint32 // CRC-32C of the raw data
}

var magic = [4]byte{'W', 'L', 'Z', '1'}

func (h blockHeader) put(b []byte) {
	copy(b, magic[:])
	binary.LittleEndian.PutUint32(b[4:], h.Flags)
	binary.LittleEndian.PutUint64(b[8:], uint64(h.Offset))
	binary.LittleEndian.PutUint32(b[16:], h.Raw)
	binary.LittleEndian.PutUint32(b[20:], h.Stored)
	binary.LittleEndian.PutUint32(b[24:], h.Sum)
	binary.LittleEndian.PutUint32(b[28:], crc32.Checksum(b[:28], castagnoli))
}

func parseHeader(b []byte) (blockHeader, error) {
	if [4]byte(b[:4]) != magic || crc32.Checksum(b[:28], castagnoli) != binary.LittleEndian.Uint32(b[28:]) {
		return blockHeader{}, ErrCorrupt
	}
	h := blockHeader{
		Flags:  binary.LittleEndian.Uint32(b[4:]),
		Offset: int64(binary.LittleEndian.Uint64(b[8:])),
		Raw:    binary.LittleEndian.Uint32(b[16:]),
		Stored: binary.LittleEndian.Uint32(b[20:]),
		Sum:    binary.LittleEndian.Uint32(b[24:]),
	}
	if h.Raw == 0 || h.Raw > BlockSize || h.Stored == 0 || h.Stored > maxStored || h.Offset < 0 ||
		(h.Flags&flagZstd == 0 && h.Stored != h.Raw) {
		return blockHeader{}, ErrCorrupt
	}
	return h, nil
}

// Validate rejects an index that could write outside the folders it is meant for.
// Packages arrive on removable media, so nothing in them is trusted.
func (ix *Index) Validate() error {
	if ix.Format > FormatVersion {
		return ErrFormat
	}
	if ix.Format < 1 || !validSet(ix.Set) || !steam.ValidAppID(ix.AppID) || !steam.ValidDirName(ix.InstallDir) {
		return ErrCorrupt
	}
	var sum int64
	for _, f := range ix.Files {
		if f.Size < 0 || sum+f.Size < sum {
			return ErrCorrupt
		}
		sum += f.Size
		switch f.Root {
		case RootGame:
			if !safeRel(f.Path) {
				return ErrUnsafePath
			}
		case RootDepot:
			if !steam.ValidDepotManifest(f.Path) {
				return ErrUnsafePath
			}
		default:
			return ErrCorrupt
		}
	}
	for _, d := range ix.Dirs {
		if !safeRel(d) {
			return ErrUnsafePath
		}
	}
	if sum != ix.Size {
		return ErrCorrupt
	}
	return nil
}

func validSet(s string) bool {
	if len(s) != 12 {
		return false
	}
	return strings.Trim(s, "0123456789abcdef") == ""
}

func safeRel(p string) bool {
	if p == "" || len(p) > 4096 || path.Clean(p) != p || strings.HasPrefix(p, "/") {
		return false
	}
	for _, seg := range strings.Split(p, "/") {
		if !steam.ValidDirName(seg) {
			return false
		}
	}
	return true
}

// segment is the piece of one file that falls into a block.
type segment struct {
	file  int
	off   int64 // offset inside the file
	at, n int   // position and length inside the block
}

// cursor walks the logical stream and yields the segments of consecutive blocks.
type cursor struct {
	files []File
	i     int
	off   int64
}

func (c *cursor) next(n int) []segment {
	var segs []segment
	at := 0
	for c.i < len(c.files) {
		left := c.files[c.i].Size - c.off
		if left > int64(n-at) {
			if at == n {
				break
			}
			left = int64(n - at)
		}
		segs = append(segs, segment{file: c.i, off: c.off, at: at, n: int(left)})
		at += int(left)
		c.off += left
		if c.off < c.files[c.i].Size {
			break
		}
		c.i, c.off = c.i+1, 0
	}
	return segs
}
