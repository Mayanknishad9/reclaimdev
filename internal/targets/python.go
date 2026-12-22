package targets

import (
	"os"
	"path/filepath"
)

var pythonTargets = []Target{
	{Name: "pip", Kind: "cache", Clean: []string{"pip", "cache", "purge"}, Env: "PIP_CACHE_DIR", Paths: func() []string {
		return []string{first(os.Getenv("PIP_CACHE_DIR"), byOS(
			filepath.Join(cacheDir(), "pip", "Cache"),
			filepath.Join(cacheDir(), "pip"),
			filepath.Join(cacheDir(), "pip")))}
	}},
	{Name: "uv", Kind: "cache", Clean: []string{"uv", "cache", "clean"}, Env: "UV_CACHE_DIR", Paths: func() []string {
		xdg := filepath.Join(first(os.Getenv("XDG_CACHE_HOME"), filepath.Join(home(), ".cache")), "uv")
		return []string{first(os.Getenv("UV_CACHE_DIR"), byOS(filepath.Join(cacheDir(), "uv", "cache"), xdg, xdg))}
	}},
}
