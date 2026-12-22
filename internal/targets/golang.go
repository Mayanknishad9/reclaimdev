package targets

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var goTargets = []Target{
	{Name: "go-build", Kind: "cache", Clean: []string{"go", "clean", "-cache"}, Env: "GOCACHE", Paths: func() []string {
		return []string{goEnv("GOCACHE", filepath.Join(cacheDir(), "go-build"))}
	}},
	{Name: "go-mod", Kind: "cache", Clean: []string{"go", "clean", "-modcache"}, Env: "GOMODCACHE", Paths: func() []string {
		gopath := first(strings.Split(os.Getenv("GOPATH"), string(os.PathListSeparator))[0], filepath.Join(home(), "go"))
		return []string{goEnv("GOMODCACHE", filepath.Join(gopath, "pkg", "mod"))}
	}},
}

// goEnv reads an env override, then `go env`, then falls back to def.
func goEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	if out, err := exec.Command("go", "env", key).Output(); err == nil {
		if v := strings.TrimSpace(string(out)); v != "" && v != "off" {
			return v
		}
	}
	return def
}
