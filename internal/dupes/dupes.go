// Package dupes finds identical large files (model weights) across directories.
package dupes

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// Group is a set of files with identical content.
type Group struct {
	Size  int64
	Paths []string
}

// Wasted is the space the extra copies take.
func (g Group) Wasted() int64 { return g.Size * int64(len(g.Paths)-1) }

const edge = 1 << 20

// Find returns groups of identical files larger than min bytes under dirs.
// Candidates are matched by size, then by a hash of the first and last 1 MB,
// then confirmed with a full SHA-256. Hard links to the same file count once.
func Find(dirs []string, min int64) []Group {
	bySize := map[int64][]string{}
	infos := map[string]os.FileInfo{}
	for _, d := range dirs {
		filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err != nil || !e.Type().IsRegular() {
				return nil
			}
			info, err := e.Info()
			if err != nil || info.Size() <= min {
				return nil
			}
			for _, q := range bySize[info.Size()] {
				if os.SameFile(infos[q], info) {
					return nil // hard link or overlapping dir: same file
				}
			}
			bySize[info.Size()] = append(bySize[info.Size()], p)
			infos[p] = info
			return nil
		})
	}
	var out []Group
	for size, paths := range bySize {
		if len(paths) < 2 {
			continue
		}
		for _, g := range groupBy(paths, func(p string) string { return partialHash(p, size) }) {
			for _, g := range groupBy(g, fullHash) {
				out = append(out, Group{Size: size, Paths: g})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Wasted() > out[j].Wasted() })
	return out
}

func groupBy(paths []string, key func(string) string) [][]string {
	m := map[string][]string{}
	for _, p := range paths {
		if k := key(p); k != "" {
			m[k] = append(m[k], p)
		}
	}
	var out [][]string
	for _, g := range m {
		if len(g) > 1 {
			sort.Strings(g)
			out = append(out, g)
		}
	}
	return out
}

func partialHash(p string, size int64) string {
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	binary.Write(h, binary.LittleEndian, size)
	if _, err := io.CopyN(h, f, min(edge, size)); err != nil {
		return ""
	}
	if size > edge {
		if _, err := f.Seek(-min(edge, size-edge), io.SeekEnd); err != nil {
			return ""
		}
		if _, err := io.Copy(h, f); err != nil {
			return ""
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func fullHash(p string) string {
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
