// Package walk sizes directory trees concurrently without following links.
package walk

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
)

// Files counts regular files seen so far, for progress output.
var Files atomic.Int64

// sem bounds the extra goroutines shared by all Size calls.
var sem = make(chan struct{}, runtime.NumCPU()*4)

// Size returns the total byte size of regular files under root.
// Symlinks, junctions and other reparse points are neither followed nor counted.
func Size(root string) int64 {
	fi, err := os.Lstat(root)
	if err != nil {
		return 0
	}
	if fi.Mode().IsRegular() {
		return fi.Size()
	}
	if fi.Mode().Type() != fs.ModeDir {
		return 0
	}
	var total atomic.Int64
	var wg sync.WaitGroup
	var visit func(dir string)
	visit = func(dir string) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			t := e.Type()
			switch {
			case t == fs.ModeDir: // plain directory only: junctions report ModeIrregular, symlinks ModeSymlink
				p := filepath.Join(dir, e.Name())
				select {
				case sem <- struct{}{}:
					wg.Add(1)
					go func() {
						defer func() { <-sem; wg.Done() }()
						visit(p)
					}()
				default:
					visit(p)
				}
			case t.IsRegular():
				if info, err := e.Info(); err == nil {
					total.Add(info.Size())
					Files.Add(1)
				}
			}
		}
	}
	visit(root)
	wg.Wait()
	return total.Load()
}

// FormatSize prints bytes with 1024-based units, like Windows Explorer.
func FormatSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit && exp < 4; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %s", float64(n)/float64(div), []string{"KB", "MB", "GB", "TB", "PB"}[exp])
}
