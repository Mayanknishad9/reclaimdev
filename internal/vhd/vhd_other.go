//go:build !windows

package vhd

import (
	"errors"
	"io"
)

// Supported reports whether compaction applies on this OS.
const Supported = false

func Find() []Disk                          { return nil }
func IsAdmin() bool                         { return false }
func HasOptimizeVHD() bool                  { return false }
func Compact([]Disk, bool, io.Writer) error { return errors.New("compact is Windows-only") }
