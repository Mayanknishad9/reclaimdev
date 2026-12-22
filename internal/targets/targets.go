// Package targets knows where developer caches and build artifacts live and how to clean them.
package targets

import (
	"fmt"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Mayanknishad9/reclaimdev/internal/walk"
)

// Target is one cache family at a known location.
type Target struct {
	Name  string          // group name used by `clean`
	Kind  string          // "cache" or "model"
	Paths func() []string // candidate directories; missing and relative ones are skipped
	Clean []string        // the tool's own clean command; nil means remove the directory
	Env   string          // variable that points Clean at the listed directory
}

// All lists every cache and model target.
func All() []Target {
	return slices.Concat(nodeTargets, pythonTargets, goTargets, rustTargets, jvmTargets, dotnetTargets, modelTargets)
}

// Item is one thing found on disk.
type Item struct {
	Group      string   `json:"group"`
	Kind       string   `json:"kind"` // vhd, cache, model, project, dupe
	Name       string   `json:"name,omitempty"`
	Path       string   `json:"path"`
	Size       int64    `json:"size"`
	Duplicates []string `json:"duplicates,omitempty"`
	clean      []string
	env        string
}

// Options controls project discovery.
type Options struct {
	Roots     []string
	OlderThan time.Duration
}

// GroupNames lists the names `clean` accepts, plus the all-caches and all-projects aliases.
func GroupNames() []string {
	var names []string
	for _, t := range All() {
		if !slices.Contains(names, t.Name) {
			names = append(names, t.Name)
		}
	}
	return append(append(names, projectGroups...), "all-caches", "all-projects")
}

// Resolve turns clean arguments into a set of group names.
func Resolve(args []string) (map[string]bool, error) {
	out := map[string]bool{}
	for _, a := range args {
		switch a {
		case "all-caches":
			for _, t := range All() {
				if t.Kind == "cache" {
					out[t.Name] = true
				}
			}
		case "all-projects":
			for _, g := range projectGroups {
				out[g] = true
			}
		default:
			if !slices.Contains(GroupNames(), a) {
				return nil, fmt.Errorf("unknown target %q; valid: %s", a, strings.Join(GroupNames(), ", "))
			}
			out[a] = true
		}
	}
	return out, nil
}

// Scan finds and sizes caches, models and project artifacts. groups == nil means everything.
func Scan(o Options, groups map[string]bool) []Item {
	want := func(g string) bool { return groups == nil || groups[g] }
	var items []Item
	seen := map[string]bool{}
	for _, t := range All() {
		if !want(t.Name) {
			continue
		}
		for _, p := range t.Paths() {
			if !filepath.IsAbs(p) {
				continue // an unset HOME or LOCALAPPDATA must not resolve to the working directory
			}
			p = filepath.Clean(p)
			if k := strings.ToLower(p); !seen[k] && isDir(p) {
				seen[k] = true
				items = append(items, Item{Group: t.Name, Kind: t.Kind, Path: p, clean: t.Clean, env: t.Env})
			}
		}
	}
	items = append(items, findProjects(o, want)...)

	var wg sync.WaitGroup
	limit := make(chan struct{}, runtime.NumCPU()*2)
	for i := range items {
		wg.Add(1)
		limit <- struct{}{}
		go func() {
			defer func() { <-limit; wg.Done() }()
			items[i].Size = walk.Size(items[i].Path)
		}()
	}
	wg.Wait()
	return items
}

// Method says how Clean will remove the item.
func Method(it Item, permanent bool) string {
	if tool(it) {
		return strings.Join(it.clean, " ")
	}
	if permanent || !CanTrash {
		return "delete permanently"
	}
	return "move to Recycle Bin"
}

func tool(it Item) bool {
	if len(it.clean) == 0 {
		return false
	}
	_, err := exec.LookPath(it.clean[0])
	return err == nil
}

// Clean removes one item returned by Scan. It refuses links, junctions,
// filesystem roots, and the user's own folders or any of their parents.
func Clean(it Item, permanent bool) error {
	fi, err := os.Lstat(it.Path)
	if err != nil {
		return err
	}
	if fi.Mode().Type() != fs.ModeDir {
		return fmt.Errorf("refusing %s: not a plain directory (symlink or junction?)", it.Path)
	}
	abs, err := filepath.Abs(it.Path)
	if err != nil {
		return err
	}
	if filepath.Dir(abs) == abs {
		return fmt.Errorf("refusing %s: filesystem root", abs)
	}
	for _, p := range protected() {
		if sameOrInside(p, abs, fi) {
			return fmt.Errorf("refusing %s: it is or contains %s", abs, p)
		}
	}
	if tool(it) {
		cmd := exec.Command(it.clean[0], it.clean[1:]...)
		cmd.Dir = home() // project config in the working directory must not redirect the tool
		if it.env != "" {
			cmd.Env = append(os.Environ(), it.env+"="+abs)
		}
		cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
		return cmd.Run()
	}
	if permanent || !CanTrash {
		return os.RemoveAll(abs)
	}
	return trash(abs)
}

// protected lists user folders Clean must never remove, even if a cache variable points at one.
func protected() []string {
	out := append(DefaultRoots(), cacheDir(), configDir())
	if h := home(); h != "" {
		out = append(out, h, filepath.Join(h, "Desktop"), filepath.Join(h, "Documents"), filepath.Join(h, "Downloads"))
	}
	return slices.DeleteFunc(out, func(p string) bool { return p == "" })
}

// sameOrInside reports whether p is dir or lies inside it. Comparing file identity
// catches links, 8.3 names and other spellings of the same folder.
func sameOrInside(p, dir string, info fs.FileInfo) bool {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	for {
		if strings.EqualFold(p, dir) {
			return true
		}
		if fi, err := os.Stat(p); err == nil && os.SameFile(fi, info) {
			return true
		}
		if filepath.Dir(p) == p {
			return false
		}
		p = filepath.Dir(p)
	}
}

// ParseAge parses "30d" (days) or any time.ParseDuration value.
func ParseAge(s string) (time.Duration, error) {
	if d, ok := strings.CutSuffix(s, "d"); ok {
		n, err := strconv.Atoi(d)
		if err != nil || n < 0 || n > int(math.MaxInt64/(24*time.Hour)) {
			return 0, fmt.Errorf("bad age %q", s)
		}
		return time.Duration(n) * 24 * time.Hour, nil
	}
	age, err := time.ParseDuration(s)
	if err == nil && age < 0 {
		return 0, fmt.Errorf("bad age %q", s)
	}
	return age, err
}

// DefaultRoots returns the usual project folders under home that exist.
func DefaultRoots() []string {
	if home() == "" {
		return nil
	}
	var out []string
	for _, r := range []string{"source", "code", "projects", "dev", filepath.Join("Documents", "GitHub"), "oss"} {
		if p := filepath.Join(home(), r); isDir(p) {
			out = append(out, p)
		}
	}
	return out
}

// SortBySize sorts biggest first.
func SortBySize(items []Item) {
	sort.SliceStable(items, func(i, j int) bool { return items[i].Size > items[j].Size })
}

func home() string { h, _ := os.UserHomeDir(); return h }

func cacheDir() string { c, _ := os.UserCacheDir(); return c }

func configDir() string { c, _ := os.UserConfigDir(); return c }

// first returns the first non-empty value.
func first(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// byOS picks a value for windows, darwin, or anything else.
func byOS(windows, darwin, other string) string {
	switch runtime.GOOS {
	case "windows":
		return windows
	case "darwin":
		return darwin
	}
	return other
}

func isDir(p string) bool {
	fi, err := os.Lstat(p)
	return err == nil && fi.Mode().Type() == fs.ModeDir
}
