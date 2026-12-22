package targets

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var projectGroups = []string{"node_modules", "venv", "cargo-target", "gradle"}

var projectRules = []struct {
	group, dir string
	ok         func(parent, path string) bool
}{
	{"node_modules", "node_modules", func(parent, _ string) bool { return exists(parent, "package.json") }},
	{"venv", ".venv", isVenv},
	{"venv", "venv", isVenv},
	{"cargo-target", "target", func(parent, _ string) bool { return exists(parent, "Cargo.toml") }},
	{"gradle", "build", isGradle},
	{"gradle", ".gradle", isGradle},
}

func isVenv(_, path string) bool { return exists(path, "pyvenv.cfg") }

func isGradle(parent, _ string) bool {
	return exists(parent, "build.gradle") || exists(parent, "build.gradle.kts") ||
		exists(parent, "settings.gradle") || exists(parent, "settings.gradle.kts")
}

func exists(dir, name string) bool {
	_, err := os.Lstat(filepath.Join(dir, name))
	return err == nil
}

// artifactNames are ignored when judging how recently a project changed.
var artifactNames = map[string]bool{"node_modules": true, ".venv": true, "venv": true, "target": true, "build": true, ".gradle": true, ".git": true}

// newest returns the latest mtime of a project's top-level entries, ignoring artifact dirs.
// If there are none it uses the project folder itself; if it cannot tell, it returns now.
func newest(dir string) time.Time {
	var t time.Time
	entries, err := os.ReadDir(dir)
	if err != nil {
		return time.Now()
	}
	for _, e := range entries {
		if artifactNames[e.Name()] {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return time.Now()
		}
		if info.ModTime().After(t) {
			t = info.ModTime()
		}
	}
	if t.IsZero() {
		info, err := os.Stat(dir)
		if err != nil {
			return time.Now()
		}
		return info.ModTime()
	}
	return t
}

// findProjects walks roots for artifact dirs of projects untouched for o.OlderThan.
// It never follows links or junctions and skips hidden dirs it does not recognise
// and the per-user app data folders, where installed programs keep their own node_modules.
func findProjects(o Options, want func(string) bool) []Item {
	if !want("node_modules") && !want("venv") && !want("cargo-target") && !want("gradle") {
		return nil
	}
	cutoff := time.Now().Add(-o.OlderThan)
	var mu sync.Mutex
	var out []Item
	seen := map[string]bool{} // roots may overlap
	var wg sync.WaitGroup
	for _, root := range o.Roots {
		if a, err := filepath.Abs(root); err == nil {
			root = a
		}
		if r, err := filepath.EvalSymlinks(root); err == nil {
			root = r // an explicit root may itself be a link; nothing below it is followed
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
				if err != nil || !d.IsDir() || p == root {
					return nil
				}
				name, parent := d.Name(), filepath.Dir(p)
				for _, r := range projectRules {
					if name == r.dir && r.ok(parent, p) {
						if want(r.group) && newest(parent).Before(cutoff) {
							mu.Lock()
							if !seen[p] {
								seen[p] = true
								out = append(out, Item{Group: r.group, Kind: "project", Path: p})
							}
							mu.Unlock()
						}
						return fs.SkipDir
					}
				}
				if name == "node_modules" || strings.HasPrefix(name, ".") || strings.EqualFold(p, cacheDir()) || strings.EqualFold(p, configDir()) {
					return fs.SkipDir
				}
				return nil
			})
		}()
	}
	wg.Wait()
	return out
}
