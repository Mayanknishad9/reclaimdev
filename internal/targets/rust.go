package targets

import (
	"os"
	"path/filepath"
)

// cargo has no built-in cache clean; registry and git checkouts are re-downloaded on demand.
var rustTargets = []Target{
	{Name: "cargo", Kind: "cache", Paths: func() []string {
		c := first(os.Getenv("CARGO_HOME"), filepath.Join(home(), ".cargo"))
		return []string{filepath.Join(c, "registry"), filepath.Join(c, "git")}
	}},
}
