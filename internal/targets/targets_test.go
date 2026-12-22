package targets

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func paths(t *testing.T, name string) []string {
	t.Helper()
	for _, tg := range All() {
		if tg.Name == name {
			return tg.Paths()
		}
	}
	t.Fatalf("no target %q", name)
	return nil
}

func TestEnvOverrides(t *testing.T) {
	d := t.TempDir()
	for _, c := range []struct {
		target, env, val, want string
	}{
		{"npm", "npm_config_cache", d + "/npm", d + "/npm"},
		{"yarn", "YARN_CACHE_FOLDER", d + "/yarn", d + "/yarn"},
		{"pip", "PIP_CACHE_DIR", d + "/pip", d + "/pip"},
		{"uv", "UV_CACHE_DIR", d + "/uv", d + "/uv"},
		{"go-build", "GOCACHE", d + "/gocache", d + "/gocache"},
		{"go-mod", "GOMODCACHE", d + "/gomod", d + "/gomod"},
		{"cargo", "CARGO_HOME", d + "/cargo", filepath.Join(d+"/cargo", "registry")},
		{"gradle-cache", "GRADLE_USER_HOME", d + "/gradle", filepath.Join(d+"/gradle", "caches")},
		{"nuget", "NUGET_PACKAGES", d + "/nuget", d + "/nuget"},
		{"huggingface", "HF_HOME", d + "/hf", filepath.Join(d+"/hf", "hub")},
		{"huggingface", "HF_HUB_CACHE", d + "/hub", d + "/hub"},
		{"ollama", "OLLAMA_MODELS", d + "/ollama", d + "/ollama"},
	} {
		t.Run(c.target+"/"+c.env, func(t *testing.T) {
			t.Setenv(c.env, c.val)
			if got := paths(t, c.target); !slices.Contains(got, c.want) {
				t.Errorf("%s with %s=%s: got %v, want %s", c.target, c.env, c.val, got, c.want)
			}
		})
	}
}

func TestDefaultsUseHome(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	t.Setenv("CARGO_HOME", "")
	t.Setenv("OLLAMA_MODELS", "")
	for target, want := range map[string]string{
		"cargo":  filepath.Join(h, ".cargo", "git", "db"),
		"maven":  filepath.Join(h, ".m2", "repository"),
		"ollama": filepath.Join(h, ".ollama", "models"),
	} {
		if got := paths(t, target); !slices.Contains(got, want) {
			t.Errorf("%s: got %v, want %s", target, got, want)
		}
	}
}

func TestResolve(t *testing.T) {
	g, err := Resolve([]string{"all-caches", "node_modules"})
	if err != nil {
		t.Fatal(err)
	}
	if !g["npm"] || !g["go-mod"] || !g["node_modules"] || g["ollama"] || g["venv"] {
		t.Fatalf("bad groups: %v", g)
	}
	if _, err := Resolve([]string{"nope"}); err == nil {
		t.Fatal("want error for unknown target")
	}
}

func TestParseAge(t *testing.T) {
	for in, want := range map[string]time.Duration{"30d": 30 * 24 * time.Hour, "0d": 0, "12h": 12 * time.Hour} {
		if got, err := ParseAge(in); err != nil || got != want {
			t.Errorf("ParseAge(%q) = %v, %v", in, got, err)
		}
	}
	// A negative or overflowing age puts the cutoff in the future and matches every project.
	for _, in := range []string{"xd", "-1d", "-5h", "200000d"} {
		if got, err := ParseAge(in); err == nil {
			t.Errorf("ParseAge(%q) = %v, want error", in, got)
		}
	}
}

func mk(t *testing.T, p string, mtime time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, mtime, mtime); err != nil {
		t.Fatal(err)
	}
}

func TestOlderThan(t *testing.T) {
	now := time.Now()
	root := t.TempDir()
	mk(t, filepath.Join(root, "old", "package.json"), now.AddDate(0, 0, -60))
	mk(t, filepath.Join(root, "old", "node_modules", "x", "i.js"), now) // artifact mtime is ignored
	mk(t, filepath.Join(root, "new", "package.json"), now)
	mk(t, filepath.Join(root, "new", "node_modules", "x", "i.js"), now)
	mk(t, filepath.Join(root, "rs", "Cargo.toml"), now.AddDate(0, 0, -90))
	mk(t, filepath.Join(root, "rs", "target", "debug", "a"), now)
	mk(t, filepath.Join(root, "notrust", "target", "a"), now.AddDate(0, 0, -90)) // no Cargo.toml
	mk(t, filepath.Join(root, "py", "app.py"), now.AddDate(0, 0, -90))
	mk(t, filepath.Join(root, "py", ".venv", "pyvenv.cfg"), now)

	for _, c := range []struct {
		age  time.Duration
		want []string
	}{
		{30 * 24 * time.Hour, []string{"old", "py", "rs"}},
		{0, []string{"new", "old", "py", "rs"}},
		{365 * 24 * time.Hour, nil},
	} {
		var got []string
		for _, it := range Scan(Options{Roots: []string{root}, OlderThan: c.age}, map[string]bool{"node_modules": true, "cargo-target": true, "venv": true}) {
			got = append(got, filepath.Base(filepath.Dir(it.Path)))
		}
		slices.Sort(got)
		if !slices.Equal(got, c.want) {
			t.Errorf("older than %v: got %v, want %v", c.age, got, c.want)
		}
	}
}

// link makes a symlink, or a junction on Windows without symlink rights.
func link(t *testing.T, target, name string) {
	t.Helper()
	if err := os.Symlink(target, name); err == nil {
		return
	}
	if runtime.GOOS == "windows" {
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", name, target).CombinedOutput(); err == nil {
			return
		} else {
			t.Logf("mklink: %s", out)
		}
	}
	t.Skip("cannot create links here")
}

func TestCleanOnlyMatchedAndNoEscape(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	root, _ = filepath.EvalSymlinks(root) // macOS: /var is a link to /private/var
	old := time.Now().AddDate(0, 0, -60)
	secret := filepath.Join(outside, "keep.txt")
	mk(t, secret, old)
	mk(t, filepath.Join(root, "app", "package.json"), old)
	mk(t, filepath.Join(root, "app", "src", "index.js"), old)
	mk(t, filepath.Join(root, "app", "node_modules", "dep", "index.js"), old)
	link(t, outside, filepath.Join(root, "app", "node_modules", "escape")) // link inside a target
	mk(t, filepath.Join(root, "linked", "package.json"), old)
	link(t, outside, filepath.Join(root, "linked", "node_modules")) // the target itself is a link

	items := Scan(Options{Roots: []string{root}}, map[string]bool{"node_modules": true})
	if len(items) != 1 || items[0].Path != filepath.Join(root, "app", "node_modules") {
		t.Fatalf("scan found %+v, want only app/node_modules", items)
	}
	if err := Clean(items[0], true); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{secret, filepath.Join(root, "app", "src", "index.js"), filepath.Join(root, "app", "package.json")} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s was removed: %v", p, err)
		}
	}
	if _, err := os.Stat(items[0].Path); !os.IsNotExist(err) {
		t.Errorf("node_modules still there: %v", err)
	}
	// A hand-made item pointing at the link must be refused.
	if err := Clean(Item{Group: "node_modules", Kind: "project", Path: filepath.Join(root, "linked", "node_modules")}, true); err == nil {
		t.Error("Clean followed a link")
	}
	if _, err := os.Stat(secret); err != nil {
		t.Errorf("outside file removed: %v", err)
	}
}

func TestCleanRefusesHome(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	for _, p := range []string{h, filepath.Dir(h)} {
		if err := Clean(Item{Path: p}, true); err == nil {
			t.Errorf("Clean(%s) allowed", p)
		}
	}
	if _, err := os.Stat(h); err != nil {
		t.Fatal(err)
	}
}

func TestCleanRefusesUserFolders(t *testing.T) {
	base := t.TempDir()
	h := filepath.Join(base, "users", "me")
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	t.Setenv("LOCALAPPDATA", filepath.Join(h, "AppData", "Local"))
	t.Setenv("APPDATA", filepath.Join(h, "AppData", "Roaming"))
	for _, d := range []string{"Documents", "oss", filepath.Join("AppData", "Local")} {
		mk(t, filepath.Join(h, d, "keep.txt"), time.Now())
	}
	alias := filepath.Join(base, "alias")
	link(t, filepath.Join(base, "users"), alias)
	for _, p := range []string{
		filepath.Join(h, "Documents"),
		filepath.Join(h, "oss"),
		cacheDir(),
		filepath.Join(alias, "me"), // home spelled through a link
	} {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := Clean(Item{Path: p}, true); err == nil {
			t.Errorf("Clean(%s) allowed", p)
		}
	}
}

func TestScanIgnoresRelativePaths(t *testing.T) {
	wd := t.TempDir()
	t.Chdir(wd)
	// With no home or LOCALAPPDATA, defaults like "npm-cache" would resolve inside the working directory.
	for _, k := range []string{"HOME", "USERPROFILE", "LOCALAPPDATA", "XDG_CACHE_HOME", "npm_config_cache", "GRADLE_USER_HOME"} {
		t.Setenv(k, "")
	}
	t.Setenv("OLLAMA_MODELS", "models")
	for _, d := range []string{"npm-cache", ".npm", ".gradle/caches", "models", "code"} {
		mk(t, filepath.Join(wd, d, "f"), time.Now())
	}
	for _, it := range Scan(Options{}, map[string]bool{"npm": true, "gradle-cache": true, "ollama": true}) {
		if !filepath.IsAbs(it.Path) {
			t.Errorf("scan returned relative path %s", it.Path)
		}
	}
	if r := DefaultRoots(); len(r) != 0 {
		t.Errorf("DefaultRoots without a home = %v", r)
	}
}

func TestCargoHomeAtHomeSparesGitFolder(t *testing.T) {
	h := t.TempDir()
	t.Setenv("CARGO_HOME", h)
	mk(t, filepath.Join(h, "git", "my-repo", "main.go"), time.Now())
	if items := Scan(Options{}, map[string]bool{"cargo": true}); len(items) != 0 {
		t.Errorf("got %+v, want nothing", items)
	}
}

func TestProjectMatching(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	old := time.Now().AddDate(0, 0, -60)
	t.Setenv("LOCALAPPDATA", filepath.Join(root, "AppData", "Local"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(root, "AppData", "Local"))
	t.Setenv("HOME", root)
	mk(t, filepath.Join(root, "app", "package.json"), old)
	mk(t, filepath.Join(root, "app", "node_modules", "a", "i.js"), old)
	mk(t, filepath.Join(root, "global", "node_modules", "npm", "i.js"), old)            // npm -g prefix: no package.json
	mk(t, filepath.Join(root, "fresh", ".venv", "pyvenv.cfg"), old)                     // nothing else to date it by
	mk(t, filepath.Join(cacheDir(), "Programs", "editor", "package.json"), old)         // installed app
	mk(t, filepath.Join(cacheDir(), "Programs", "editor", "node_modules", "a.js"), old) // installed app

	// Overlapping roots must not list a folder twice.
	items := Scan(Options{Roots: []string{root, filepath.Join(root, "app")}, OlderThan: 24 * time.Hour}, map[string]bool{"node_modules": true, "venv": true})
	if len(items) != 1 || items[0].Path != filepath.Join(root, "app", "node_modules") {
		t.Errorf("got %+v, want only app/node_modules", items)
	}
}

// TestToolHelper stands in for a tool's clean command.
func TestToolHelper(t *testing.T) {
	if out := os.Getenv("TOOL_HELPER_OUT"); out != "" {
		wd, _ := os.Getwd()
		os.WriteFile(out, []byte(wd+"\n"+os.Getenv("FAKE_CACHE")), 0o644)
	}
}

func TestCleanToolUsesListedFolder(t *testing.T) {
	h, cache, project := t.TempDir(), t.TempDir(), t.TempDir()
	h, _ = filepath.EvalSymlinks(h)
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	out := filepath.Join(t.TempDir(), "out")
	t.Setenv("TOOL_HELPER_OUT", out)
	t.Chdir(project) // project config here must not redirect the tool
	if err := Clean(Item{Path: cache, clean: []string{os.Args[0], "-test.run=^TestToolHelper$"}, env: "FAKE_CACHE"}, false); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if want := h + "\n" + cache; string(b) != want {
		t.Errorf("tool ran with dir and cache %q, want %q", b, want)
	}
}
