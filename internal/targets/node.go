package targets

import (
	"os"
	"path/filepath"
)

var nodeTargets = []Target{
	{Name: "npm", Kind: "cache", Clean: []string{"npm", "cache", "clean", "--force"}, Env: "npm_config_cache", Paths: func() []string {
		return []string{first(os.Getenv("npm_config_cache"), byOS(
			filepath.Join(os.Getenv("LOCALAPPDATA"), "npm-cache"),
			filepath.Join(home(), ".npm"),
			filepath.Join(home(), ".npm")))}
	}},
	// pnpm store prune only drops packages no project references, so links stay valid.
	{Name: "pnpm", Kind: "cache", Clean: []string{"pnpm", "store", "prune"}, Paths: func() []string {
		return []string{byOS(
			filepath.Join(os.Getenv("LOCALAPPDATA"), "pnpm", "store"),
			filepath.Join(home(), "Library", "pnpm", "store"),
			filepath.Join(first(os.Getenv("XDG_DATA_HOME"), filepath.Join(home(), ".local", "share")), "pnpm", "store"))}
	}},
	{Name: "yarn", Kind: "cache", Clean: []string{"yarn", "cache", "clean"}, Env: "YARN_CACHE_FOLDER", Paths: func() []string {
		return []string{first(os.Getenv("YARN_CACHE_FOLDER"), byOS(
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Yarn", "Cache"),
			filepath.Join(cacheDir(), "Yarn"),
			filepath.Join(cacheDir(), "yarn")))}
	}},
}
