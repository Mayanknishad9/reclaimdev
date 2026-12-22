package dupes

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestFind(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	const n = 3 << 20 // > 2 MB so first/last 1 MB do not cover the middle
	data := make([]byte, n)
	for i := range data {
		data[i] = byte(i * 7)
	}
	middle := append([]byte(nil), data...)
	middle[n/2]++ // same size, same edges, different content

	write := func(p string, d []byte) string {
		t.Helper()
		if err := os.WriteFile(p, d, 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	x := write(filepath.Join(a, "model.gguf"), data)
	y := write(filepath.Join(b, "sha256-abc"), data)
	write(filepath.Join(b, "middle.gguf"), middle)
	write(filepath.Join(b, "small.gguf"), data[:1000]) // below min
	write(filepath.Join(a, "other.gguf"), data[:n-1])  // different size
	if err := os.Link(x, filepath.Join(a, "hardlink.gguf")); err != nil {
		t.Log("no hard links here:", err)
	}

	got := Find([]string{a, b, a}, 2000) // a twice: overlapping roots must not double count
	if len(got) != 1 {
		t.Fatalf("got %d groups, want 1: %+v", len(got), got)
	}
	want := []string{x, y}
	if !reflect.DeepEqual(got[0].Paths, want) && !reflect.DeepEqual(got[0].Paths, []string{filepath.Join(a, "hardlink.gguf"), y}) {
		t.Fatalf("paths = %v, want %v", got[0].Paths, want)
	}
	if got[0].Wasted() != n {
		t.Fatalf("wasted = %d, want %d", got[0].Wasted(), n)
	}
}
