package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Flag parsing stops at a positional argument, so a --dry-run after it would be ignored.
func TestCompactRejectsExtraArgs(t *testing.T) {
	err := runCompact([]string{"--distro", "no-such", "distro", "--dry-run"})
	if err == nil || !strings.Contains(err.Error(), "unexpected argument") {
		t.Errorf("got %v", err)
	}
}

// --root "$UNSET" must not search the working directory.
func TestEmptyRootRejected(t *testing.T) {
	fs, _ := newFlags("clean")
	if err := fs.Set("root", ""); err == nil {
		t.Error("empty --root accepted")
	}
}

func TestCleanReportsPartialFailure(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("open files can be deleted here")
	}
	root := t.TempDir()
	for _, p := range []string{"busy", "idle"} {
		if err := os.MkdirAll(filepath.Join(root, p, "node_modules"), 0o755); err != nil {
			t.Fatal(err)
		}
		for _, f := range []string{"package.json", filepath.Join("node_modules", "a.js")} {
			if err := os.WriteFile(filepath.Join(root, p, f), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		// A file written in the current clock tick is not yet older than 0d.
		old := time.Now().Add(-time.Hour)
		if err := os.Chtimes(filepath.Join(root, p, "package.json"), old, old); err != nil {
			t.Fatal(err)
		}
	}
	f, err := os.Open(filepath.Join(root, "busy", "node_modules", "a.js"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	err = runClean([]string{"node_modules", "--root", root, "--older-than", "0d", "--permanent", "--yes"})
	if err == nil || !strings.Contains(err.Error(), "1 of 2 items failed") {
		t.Errorf("got %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "idle", "node_modules")); !os.IsNotExist(err) {
		t.Errorf("idle/node_modules not removed: %v", err)
	}
}
